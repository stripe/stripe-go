//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"encoding/json"
	"github.com/shopspring/decimal"
	"github.com/stripe/stripe-go/v87/form"
)

// Determines whether the customer's attempt to pay must be manually approved.
//
// Default is `auto`, when the customer's attempt to pay is approved automatically with no action required on your server.
//
// When set to `manual`, you must approve the customer's attempt to pay by calling [approve](https://docs.stripe.com/api/checkout/sessions/approve) from your server.
type CheckoutSessionApprovalMethod string

// List of values that CheckoutSessionApprovalMethod can take
const (
	CheckoutSessionApprovalMethodAuto   CheckoutSessionApprovalMethod = "auto"
	CheckoutSessionApprovalMethodManual CheckoutSessionApprovalMethod = "manual"
)

// Whether the fee is calculated on the amount due before or after tax.
type CheckoutSessionAutomaticPassThroughFeeCalculationBasis string

// List of values that CheckoutSessionAutomaticPassThroughFeeCalculationBasis can take
const (
	CheckoutSessionAutomaticPassThroughFeeCalculationBasisTotalAfterTax  CheckoutSessionAutomaticPassThroughFeeCalculationBasis = "total_after_tax"
	CheckoutSessionAutomaticPassThroughFeeCalculationBasisTotalBeforeTax CheckoutSessionAutomaticPassThroughFeeCalculationBasis = "total_before_tax"
)

// The status of the most recent pass-through fee calculation for this session.
type CheckoutSessionAutomaticPassThroughFeeStatus string

// List of values that CheckoutSessionAutomaticPassThroughFeeStatus can take
const (
	CheckoutSessionAutomaticPassThroughFeeStatusComplete      CheckoutSessionAutomaticPassThroughFeeStatus = "complete"
	CheckoutSessionAutomaticPassThroughFeeStatusFailed        CheckoutSessionAutomaticPassThroughFeeStatus = "failed"
	CheckoutSessionAutomaticPassThroughFeeStatusNotApplicable CheckoutSessionAutomaticPassThroughFeeStatus = "not_applicable"
	CheckoutSessionAutomaticPassThroughFeeStatusRequiresInput CheckoutSessionAutomaticPassThroughFeeStatus = "requires_input"
)

// The type of fee calculated for this session.
type CheckoutSessionAutomaticPassThroughFeeType string

// List of values that CheckoutSessionAutomaticPassThroughFeeType can take
const (
	CheckoutSessionAutomaticPassThroughFeeTypeConvenienceFee CheckoutSessionAutomaticPassThroughFeeType = "convenience_fee"
	CheckoutSessionAutomaticPassThroughFeeTypeServiceFee     CheckoutSessionAutomaticPassThroughFeeType = "service_fee"
)

// Determines which amount serves as the basis for calculating the surcharge.
type CheckoutSessionAutomaticSurchargeCalculationBasis string

// List of values that CheckoutSessionAutomaticSurchargeCalculationBasis can take
const (
	CheckoutSessionAutomaticSurchargeCalculationBasisTotalAfterTax  CheckoutSessionAutomaticSurchargeCalculationBasis = "total_after_tax"
	CheckoutSessionAutomaticSurchargeCalculationBasisTotalBeforeTax CheckoutSessionAutomaticSurchargeCalculationBasis = "total_before_tax"
)

// The surcharge provider used for this session.
type CheckoutSessionAutomaticSurchargeProvider string

// List of values that CheckoutSessionAutomaticSurchargeProvider can take
const (
	CheckoutSessionAutomaticSurchargeProviderDaikin        CheckoutSessionAutomaticSurchargeProvider = "daikin"
	CheckoutSessionAutomaticSurchargeProviderDealerfx      CheckoutSessionAutomaticSurchargeProvider = "dealerfx"
	CheckoutSessionAutomaticSurchargeProviderHeycentric    CheckoutSessionAutomaticSurchargeProvider = "heycentric"
	CheckoutSessionAutomaticSurchargeProviderInterpayments CheckoutSessionAutomaticSurchargeProvider = "interpayments"
	CheckoutSessionAutomaticSurchargeProviderProserv       CheckoutSessionAutomaticSurchargeProvider = "proserv"
	CheckoutSessionAutomaticSurchargeProviderYeeld         CheckoutSessionAutomaticSurchargeProvider = "yeeld"
)

// The status of the most recent surcharge calculation for this session.
type CheckoutSessionAutomaticSurchargeStatus string

// List of values that CheckoutSessionAutomaticSurchargeStatus can take
const (
	CheckoutSessionAutomaticSurchargeStatusComplete      CheckoutSessionAutomaticSurchargeStatus = "complete"
	CheckoutSessionAutomaticSurchargeStatusFailed        CheckoutSessionAutomaticSurchargeStatus = "failed"
	CheckoutSessionAutomaticSurchargeStatusRequiresInput CheckoutSessionAutomaticSurchargeStatus = "requires_input"
)

// Specifies whether the surcharge is considered inclusive or exclusive of taxes.
type CheckoutSessionAutomaticSurchargeTaxBehavior string

// List of values that CheckoutSessionAutomaticSurchargeTaxBehavior can take
const (
	CheckoutSessionAutomaticSurchargeTaxBehaviorExclusive   CheckoutSessionAutomaticSurchargeTaxBehavior = "exclusive"
	CheckoutSessionAutomaticSurchargeTaxBehaviorInclusive   CheckoutSessionAutomaticSurchargeTaxBehavior = "inclusive"
	CheckoutSessionAutomaticSurchargeTaxBehaviorUnspecified CheckoutSessionAutomaticSurchargeTaxBehavior = "unspecified"
)

// Controls how much address information Checkout collects when automatic tax is enabled.
type CheckoutSessionAutomaticTaxAddressCollectionPrecision string

// List of values that CheckoutSessionAutomaticTaxAddressCollectionPrecision can take
const (
	CheckoutSessionAutomaticTaxAddressCollectionPrecisionFull    CheckoutSessionAutomaticTaxAddressCollectionPrecision = "full"
	CheckoutSessionAutomaticTaxAddressCollectionPrecisionMinimal CheckoutSessionAutomaticTaxAddressCollectionPrecision = "minimal"
)

// How `automatic_tax` was set: `explicit`, `managed_payments`, or `tax_integration_configuration`.
type CheckoutSessionAutomaticTaxEnablementDetailsSource string

// List of values that CheckoutSessionAutomaticTaxEnablementDetailsSource can take
const (
	CheckoutSessionAutomaticTaxEnablementDetailsSourceExplicit                    CheckoutSessionAutomaticTaxEnablementDetailsSource = "explicit"
	CheckoutSessionAutomaticTaxEnablementDetailsSourceManagedPayments             CheckoutSessionAutomaticTaxEnablementDetailsSource = "managed_payments"
	CheckoutSessionAutomaticTaxEnablementDetailsSourceTaxIntegrationConfiguration CheckoutSessionAutomaticTaxEnablementDetailsSource = "tax_integration_configuration"
)

// Type of the account referenced.
type CheckoutSessionAutomaticTaxLiabilityType string

// List of values that CheckoutSessionAutomaticTaxLiabilityType can take
const (
	CheckoutSessionAutomaticTaxLiabilityTypeAccount     CheckoutSessionAutomaticTaxLiabilityType = "account"
	CheckoutSessionAutomaticTaxLiabilityTypeApplication CheckoutSessionAutomaticTaxLiabilityType = "application"
	CheckoutSessionAutomaticTaxLiabilityTypeSelf        CheckoutSessionAutomaticTaxLiabilityType = "self"
)

// The status of the most recent automated tax calculation for this session.
type CheckoutSessionAutomaticTaxStatus string

// List of values that CheckoutSessionAutomaticTaxStatus can take
const (
	CheckoutSessionAutomaticTaxStatusComplete               CheckoutSessionAutomaticTaxStatus = "complete"
	CheckoutSessionAutomaticTaxStatusFailed                 CheckoutSessionAutomaticTaxStatus = "failed"
	CheckoutSessionAutomaticTaxStatusRequiresLocationInputs CheckoutSessionAutomaticTaxStatus = "requires_location_inputs"
)

// Describes whether Checkout should collect the customer's billing address. Defaults to `auto`.
type CheckoutSessionBillingAddressCollection string

// List of values that CheckoutSessionBillingAddressCollection can take
const (
	CheckoutSessionBillingAddressCollectionAuto     CheckoutSessionBillingAddressCollection = "auto"
	CheckoutSessionBillingAddressCollectionRequired CheckoutSessionBillingAddressCollection = "required"
)

// The border style for the Checkout Session. Must be one of `rounded`, `rectangular`, or `pill`.
type CheckoutSessionBrandingSettingsBorderStyle string

// List of values that CheckoutSessionBrandingSettingsBorderStyle can take
const (
	CheckoutSessionBrandingSettingsBorderStylePill        CheckoutSessionBrandingSettingsBorderStyle = "pill"
	CheckoutSessionBrandingSettingsBorderStyleRectangular CheckoutSessionBrandingSettingsBorderStyle = "rectangular"
	CheckoutSessionBrandingSettingsBorderStyleRounded     CheckoutSessionBrandingSettingsBorderStyle = "rounded"
)

// The type of image for the icon. Must be one of `file` or `url`.
type CheckoutSessionBrandingSettingsIconType string

// List of values that CheckoutSessionBrandingSettingsIconType can take
const (
	CheckoutSessionBrandingSettingsIconTypeFile CheckoutSessionBrandingSettingsIconType = "file"
	CheckoutSessionBrandingSettingsIconTypeURL  CheckoutSessionBrandingSettingsIconType = "url"
)

// The type of image for the logo. Must be one of `file` or `url`.
type CheckoutSessionBrandingSettingsLogoType string

// List of values that CheckoutSessionBrandingSettingsLogoType can take
const (
	CheckoutSessionBrandingSettingsLogoTypeFile CheckoutSessionBrandingSettingsLogoType = "file"
	CheckoutSessionBrandingSettingsLogoTypeURL  CheckoutSessionBrandingSettingsLogoType = "url"
)

// The type of the tax ID, one of `ad_nrt`, `ar_cuit`, `eu_vat`, `bo_tin`, `br_cnpj`, `br_cpf`, `cn_tin`, `co_nit`, `cr_tin`, `do_rcn`, `ec_ruc`, `eu_oss_vat`, `hr_oib`, `pe_ruc`, `ro_tin`, `rs_pib`, `sv_nit`, `uy_ruc`, `ve_rif`, `vn_tin`, `gb_vat`, `nz_gst`, `au_abn`, `au_arn`, `in_gst`, `no_vat`, `no_voec`, `za_vat`, `ch_vat`, `mx_rfc`, `sg_uen`, `ru_inn`, `ru_kpp`, `ca_bn`, `hk_br`, `es_cif`, `pl_nip`, `it_cf`, `fo_vat`, `gi_tin`, `py_ruc`, `tw_vat`, `th_vat`, `jp_cn`, `jp_rn`, `jp_trn`, `li_uid`, `li_vat`, `lk_vat`, `my_itn`, `us_ein`, `kr_brn`, `ca_qst`, `ca_gst_hst`, `ca_pst_bc`, `ca_pst_mb`, `ca_pst_sk`, `my_sst`, `sg_gst`, `ae_trn`, `cl_tin`, `sa_vat`, `id_npwp`, `my_frp`, `il_vat`, `ge_vat`, `ua_vat`, `is_vat`, `bg_uic`, `hu_tin`, `si_tin`, `ke_pin`, `tr_tin`, `eg_tin`, `ph_tin`, `al_tin`, `bh_vat`, `kz_bin`, `ng_tin`, `om_vat`, `de_stn`, `ch_uid`, `tz_vat`, `uz_vat`, `uz_tin`, `md_vat`, `ma_vat`, `by_tin`, `ao_tin`, `bs_tin`, `bb_tin`, `cd_nif`, `mr_nif`, `me_pib`, `zw_tin`, `ba_tin`, `gn_nif`, `mk_vat`, `sr_fin`, `sn_ninea`, `am_tin`, `np_pan`, `tj_tin`, `ug_tin`, `zm_tin`, `kh_tin`, `aw_tin`, `az_tin`, `bd_bin`, `au_acn`, `nz_bn`, `pt_nif`, `cz_dic`, `fr_siret`, `fr_siren`, `fr_spi`, `sm_coe`, `tt_vat`, `tt_bir`, `mu_vat`, `mz_nuit`, `au_wpn`, `md_cf`, `is_kt`, `bj_ifu`, `et_tin`, `kg_tin`, `la_tin`, `cm_niu`, `cv_nif`, `bf_ifu`, `ic_nif`, `gh_tin`, `bw_vat`, `ci_vat`, or `unknown`
type CheckoutSessionCollectedInformationTaxIDType string

// List of values that CheckoutSessionCollectedInformationTaxIDType can take
const (
	CheckoutSessionCollectedInformationTaxIDTypeADNRT    CheckoutSessionCollectedInformationTaxIDType = "ad_nrt"
	CheckoutSessionCollectedInformationTaxIDTypeAETRN    CheckoutSessionCollectedInformationTaxIDType = "ae_trn"
	CheckoutSessionCollectedInformationTaxIDTypeAlTin    CheckoutSessionCollectedInformationTaxIDType = "al_tin"
	CheckoutSessionCollectedInformationTaxIDTypeAmTin    CheckoutSessionCollectedInformationTaxIDType = "am_tin"
	CheckoutSessionCollectedInformationTaxIDTypeAoTin    CheckoutSessionCollectedInformationTaxIDType = "ao_tin"
	CheckoutSessionCollectedInformationTaxIDTypeARCUIT   CheckoutSessionCollectedInformationTaxIDType = "ar_cuit"
	CheckoutSessionCollectedInformationTaxIDTypeAUABN    CheckoutSessionCollectedInformationTaxIDType = "au_abn"
	CheckoutSessionCollectedInformationTaxIDTypeAuAcn    CheckoutSessionCollectedInformationTaxIDType = "au_acn"
	CheckoutSessionCollectedInformationTaxIDTypeAUARN    CheckoutSessionCollectedInformationTaxIDType = "au_arn"
	CheckoutSessionCollectedInformationTaxIDTypeAuWpn    CheckoutSessionCollectedInformationTaxIDType = "au_wpn"
	CheckoutSessionCollectedInformationTaxIDTypeAwTin    CheckoutSessionCollectedInformationTaxIDType = "aw_tin"
	CheckoutSessionCollectedInformationTaxIDTypeAzTin    CheckoutSessionCollectedInformationTaxIDType = "az_tin"
	CheckoutSessionCollectedInformationTaxIDTypeBaTin    CheckoutSessionCollectedInformationTaxIDType = "ba_tin"
	CheckoutSessionCollectedInformationTaxIDTypeBbTin    CheckoutSessionCollectedInformationTaxIDType = "bb_tin"
	CheckoutSessionCollectedInformationTaxIDTypeBdBin    CheckoutSessionCollectedInformationTaxIDType = "bd_bin"
	CheckoutSessionCollectedInformationTaxIDTypeBfIfu    CheckoutSessionCollectedInformationTaxIDType = "bf_ifu"
	CheckoutSessionCollectedInformationTaxIDTypeBGUIC    CheckoutSessionCollectedInformationTaxIDType = "bg_uic"
	CheckoutSessionCollectedInformationTaxIDTypeBhVAT    CheckoutSessionCollectedInformationTaxIDType = "bh_vat"
	CheckoutSessionCollectedInformationTaxIDTypeBjIfu    CheckoutSessionCollectedInformationTaxIDType = "bj_ifu"
	CheckoutSessionCollectedInformationTaxIDTypeBOTIN    CheckoutSessionCollectedInformationTaxIDType = "bo_tin"
	CheckoutSessionCollectedInformationTaxIDTypeBRCNPJ   CheckoutSessionCollectedInformationTaxIDType = "br_cnpj"
	CheckoutSessionCollectedInformationTaxIDTypeBRCPF    CheckoutSessionCollectedInformationTaxIDType = "br_cpf"
	CheckoutSessionCollectedInformationTaxIDTypeBsTin    CheckoutSessionCollectedInformationTaxIDType = "bs_tin"
	CheckoutSessionCollectedInformationTaxIDTypeBwVAT    CheckoutSessionCollectedInformationTaxIDType = "bw_vat"
	CheckoutSessionCollectedInformationTaxIDTypeByTin    CheckoutSessionCollectedInformationTaxIDType = "by_tin"
	CheckoutSessionCollectedInformationTaxIDTypeCABN     CheckoutSessionCollectedInformationTaxIDType = "ca_bn"
	CheckoutSessionCollectedInformationTaxIDTypeCAGSTHST CheckoutSessionCollectedInformationTaxIDType = "ca_gst_hst"
	CheckoutSessionCollectedInformationTaxIDTypeCAPSTBC  CheckoutSessionCollectedInformationTaxIDType = "ca_pst_bc"
	CheckoutSessionCollectedInformationTaxIDTypeCAPSTMB  CheckoutSessionCollectedInformationTaxIDType = "ca_pst_mb"
	CheckoutSessionCollectedInformationTaxIDTypeCAPSTSK  CheckoutSessionCollectedInformationTaxIDType = "ca_pst_sk"
	CheckoutSessionCollectedInformationTaxIDTypeCAQST    CheckoutSessionCollectedInformationTaxIDType = "ca_qst"
	CheckoutSessionCollectedInformationTaxIDTypeCdNif    CheckoutSessionCollectedInformationTaxIDType = "cd_nif"
	CheckoutSessionCollectedInformationTaxIDTypeCHUID    CheckoutSessionCollectedInformationTaxIDType = "ch_uid"
	CheckoutSessionCollectedInformationTaxIDTypeCHVAT    CheckoutSessionCollectedInformationTaxIDType = "ch_vat"
	CheckoutSessionCollectedInformationTaxIDTypeCiVAT    CheckoutSessionCollectedInformationTaxIDType = "ci_vat"
	CheckoutSessionCollectedInformationTaxIDTypeCLTIN    CheckoutSessionCollectedInformationTaxIDType = "cl_tin"
	CheckoutSessionCollectedInformationTaxIDTypeCmNiu    CheckoutSessionCollectedInformationTaxIDType = "cm_niu"
	CheckoutSessionCollectedInformationTaxIDTypeCNTIN    CheckoutSessionCollectedInformationTaxIDType = "cn_tin"
	CheckoutSessionCollectedInformationTaxIDTypeCONIT    CheckoutSessionCollectedInformationTaxIDType = "co_nit"
	CheckoutSessionCollectedInformationTaxIDTypeCRTIN    CheckoutSessionCollectedInformationTaxIDType = "cr_tin"
	CheckoutSessionCollectedInformationTaxIDTypeCvNif    CheckoutSessionCollectedInformationTaxIDType = "cv_nif"
	CheckoutSessionCollectedInformationTaxIDTypeCzDic    CheckoutSessionCollectedInformationTaxIDType = "cz_dic"
	CheckoutSessionCollectedInformationTaxIDTypeDEStn    CheckoutSessionCollectedInformationTaxIDType = "de_stn"
	CheckoutSessionCollectedInformationTaxIDTypeDORCN    CheckoutSessionCollectedInformationTaxIDType = "do_rcn"
	CheckoutSessionCollectedInformationTaxIDTypeECRUC    CheckoutSessionCollectedInformationTaxIDType = "ec_ruc"
	CheckoutSessionCollectedInformationTaxIDTypeEGTIN    CheckoutSessionCollectedInformationTaxIDType = "eg_tin"
	CheckoutSessionCollectedInformationTaxIDTypeESCIF    CheckoutSessionCollectedInformationTaxIDType = "es_cif"
	CheckoutSessionCollectedInformationTaxIDTypeETTin    CheckoutSessionCollectedInformationTaxIDType = "et_tin"
	CheckoutSessionCollectedInformationTaxIDTypeEUOSSVAT CheckoutSessionCollectedInformationTaxIDType = "eu_oss_vat"
	CheckoutSessionCollectedInformationTaxIDTypeEUVAT    CheckoutSessionCollectedInformationTaxIDType = "eu_vat"
	CheckoutSessionCollectedInformationTaxIDTypeFoVAT    CheckoutSessionCollectedInformationTaxIDType = "fo_vat"
	CheckoutSessionCollectedInformationTaxIDTypeFRSiren  CheckoutSessionCollectedInformationTaxIDType = "fr_siren"
	CheckoutSessionCollectedInformationTaxIDTypeFRSiret  CheckoutSessionCollectedInformationTaxIDType = "fr_siret"
	CheckoutSessionCollectedInformationTaxIDTypeFRSpi    CheckoutSessionCollectedInformationTaxIDType = "fr_spi"
	CheckoutSessionCollectedInformationTaxIDTypeGBVAT    CheckoutSessionCollectedInformationTaxIDType = "gb_vat"
	CheckoutSessionCollectedInformationTaxIDTypeGEVAT    CheckoutSessionCollectedInformationTaxIDType = "ge_vat"
	CheckoutSessionCollectedInformationTaxIDTypeGhTin    CheckoutSessionCollectedInformationTaxIDType = "gh_tin"
	CheckoutSessionCollectedInformationTaxIDTypeGiTin    CheckoutSessionCollectedInformationTaxIDType = "gi_tin"
	CheckoutSessionCollectedInformationTaxIDTypeGnNif    CheckoutSessionCollectedInformationTaxIDType = "gn_nif"
	CheckoutSessionCollectedInformationTaxIDTypeHKBR     CheckoutSessionCollectedInformationTaxIDType = "hk_br"
	CheckoutSessionCollectedInformationTaxIDTypeHROIB    CheckoutSessionCollectedInformationTaxIDType = "hr_oib"
	CheckoutSessionCollectedInformationTaxIDTypeHUTIN    CheckoutSessionCollectedInformationTaxIDType = "hu_tin"
	CheckoutSessionCollectedInformationTaxIDTypeIcNif    CheckoutSessionCollectedInformationTaxIDType = "ic_nif"
	CheckoutSessionCollectedInformationTaxIDTypeIDNPWP   CheckoutSessionCollectedInformationTaxIDType = "id_npwp"
	CheckoutSessionCollectedInformationTaxIDTypeILVAT    CheckoutSessionCollectedInformationTaxIDType = "il_vat"
	CheckoutSessionCollectedInformationTaxIDTypeINGST    CheckoutSessionCollectedInformationTaxIDType = "in_gst"
	CheckoutSessionCollectedInformationTaxIDTypeIsKt     CheckoutSessionCollectedInformationTaxIDType = "is_kt"
	CheckoutSessionCollectedInformationTaxIDTypeISVAT    CheckoutSessionCollectedInformationTaxIDType = "is_vat"
	CheckoutSessionCollectedInformationTaxIDTypeITCf     CheckoutSessionCollectedInformationTaxIDType = "it_cf"
	CheckoutSessionCollectedInformationTaxIDTypeJPCN     CheckoutSessionCollectedInformationTaxIDType = "jp_cn"
	CheckoutSessionCollectedInformationTaxIDTypeJPRN     CheckoutSessionCollectedInformationTaxIDType = "jp_rn"
	CheckoutSessionCollectedInformationTaxIDTypeJPTRN    CheckoutSessionCollectedInformationTaxIDType = "jp_trn"
	CheckoutSessionCollectedInformationTaxIDTypeKEPIN    CheckoutSessionCollectedInformationTaxIDType = "ke_pin"
	CheckoutSessionCollectedInformationTaxIDTypeKgTin    CheckoutSessionCollectedInformationTaxIDType = "kg_tin"
	CheckoutSessionCollectedInformationTaxIDTypeKhTin    CheckoutSessionCollectedInformationTaxIDType = "kh_tin"
	CheckoutSessionCollectedInformationTaxIDTypeKRBRN    CheckoutSessionCollectedInformationTaxIDType = "kr_brn"
	CheckoutSessionCollectedInformationTaxIDTypeKzBin    CheckoutSessionCollectedInformationTaxIDType = "kz_bin"
	CheckoutSessionCollectedInformationTaxIDTypeLaTin    CheckoutSessionCollectedInformationTaxIDType = "la_tin"
	CheckoutSessionCollectedInformationTaxIDTypeLIUID    CheckoutSessionCollectedInformationTaxIDType = "li_uid"
	CheckoutSessionCollectedInformationTaxIDTypeLiVAT    CheckoutSessionCollectedInformationTaxIDType = "li_vat"
	CheckoutSessionCollectedInformationTaxIDTypeLkVAT    CheckoutSessionCollectedInformationTaxIDType = "lk_vat"
	CheckoutSessionCollectedInformationTaxIDTypeMaVAT    CheckoutSessionCollectedInformationTaxIDType = "ma_vat"
	CheckoutSessionCollectedInformationTaxIDTypeMdCf     CheckoutSessionCollectedInformationTaxIDType = "md_cf"
	CheckoutSessionCollectedInformationTaxIDTypeMdVAT    CheckoutSessionCollectedInformationTaxIDType = "md_vat"
	CheckoutSessionCollectedInformationTaxIDTypeMePib    CheckoutSessionCollectedInformationTaxIDType = "me_pib"
	CheckoutSessionCollectedInformationTaxIDTypeMkVAT    CheckoutSessionCollectedInformationTaxIDType = "mk_vat"
	CheckoutSessionCollectedInformationTaxIDTypeMrNif    CheckoutSessionCollectedInformationTaxIDType = "mr_nif"
	CheckoutSessionCollectedInformationTaxIDTypeMuVAT    CheckoutSessionCollectedInformationTaxIDType = "mu_vat"
	CheckoutSessionCollectedInformationTaxIDTypeMXRFC    CheckoutSessionCollectedInformationTaxIDType = "mx_rfc"
	CheckoutSessionCollectedInformationTaxIDTypeMYFRP    CheckoutSessionCollectedInformationTaxIDType = "my_frp"
	CheckoutSessionCollectedInformationTaxIDTypeMYITN    CheckoutSessionCollectedInformationTaxIDType = "my_itn"
	CheckoutSessionCollectedInformationTaxIDTypeMYSST    CheckoutSessionCollectedInformationTaxIDType = "my_sst"
	CheckoutSessionCollectedInformationTaxIDTypeMzNuit   CheckoutSessionCollectedInformationTaxIDType = "mz_nuit"
	CheckoutSessionCollectedInformationTaxIDTypeNgTin    CheckoutSessionCollectedInformationTaxIDType = "ng_tin"
	CheckoutSessionCollectedInformationTaxIDTypeNOVAT    CheckoutSessionCollectedInformationTaxIDType = "no_vat"
	CheckoutSessionCollectedInformationTaxIDTypeNOVOEC   CheckoutSessionCollectedInformationTaxIDType = "no_voec"
	CheckoutSessionCollectedInformationTaxIDTypeNpPan    CheckoutSessionCollectedInformationTaxIDType = "np_pan"
	CheckoutSessionCollectedInformationTaxIDTypeNzBn     CheckoutSessionCollectedInformationTaxIDType = "nz_bn"
	CheckoutSessionCollectedInformationTaxIDTypeNZGST    CheckoutSessionCollectedInformationTaxIDType = "nz_gst"
	CheckoutSessionCollectedInformationTaxIDTypeOmVAT    CheckoutSessionCollectedInformationTaxIDType = "om_vat"
	CheckoutSessionCollectedInformationTaxIDTypePERUC    CheckoutSessionCollectedInformationTaxIDType = "pe_ruc"
	CheckoutSessionCollectedInformationTaxIDTypePHTIN    CheckoutSessionCollectedInformationTaxIDType = "ph_tin"
	CheckoutSessionCollectedInformationTaxIDTypePLNip    CheckoutSessionCollectedInformationTaxIDType = "pl_nip"
	CheckoutSessionCollectedInformationTaxIDTypePTNif    CheckoutSessionCollectedInformationTaxIDType = "pt_nif"
	CheckoutSessionCollectedInformationTaxIDTypePyRuc    CheckoutSessionCollectedInformationTaxIDType = "py_ruc"
	CheckoutSessionCollectedInformationTaxIDTypeROTIN    CheckoutSessionCollectedInformationTaxIDType = "ro_tin"
	CheckoutSessionCollectedInformationTaxIDTypeRSPIB    CheckoutSessionCollectedInformationTaxIDType = "rs_pib"
	CheckoutSessionCollectedInformationTaxIDTypeRUINN    CheckoutSessionCollectedInformationTaxIDType = "ru_inn"
	CheckoutSessionCollectedInformationTaxIDTypeRUKPP    CheckoutSessionCollectedInformationTaxIDType = "ru_kpp"
	CheckoutSessionCollectedInformationTaxIDTypeSAVAT    CheckoutSessionCollectedInformationTaxIDType = "sa_vat"
	CheckoutSessionCollectedInformationTaxIDTypeSGGST    CheckoutSessionCollectedInformationTaxIDType = "sg_gst"
	CheckoutSessionCollectedInformationTaxIDTypeSGUEN    CheckoutSessionCollectedInformationTaxIDType = "sg_uen"
	CheckoutSessionCollectedInformationTaxIDTypeSITIN    CheckoutSessionCollectedInformationTaxIDType = "si_tin"
	CheckoutSessionCollectedInformationTaxIDTypeSmCoe    CheckoutSessionCollectedInformationTaxIDType = "sm_coe"
	CheckoutSessionCollectedInformationTaxIDTypeSnNinea  CheckoutSessionCollectedInformationTaxIDType = "sn_ninea"
	CheckoutSessionCollectedInformationTaxIDTypeSrFin    CheckoutSessionCollectedInformationTaxIDType = "sr_fin"
	CheckoutSessionCollectedInformationTaxIDTypeSVNIT    CheckoutSessionCollectedInformationTaxIDType = "sv_nit"
	CheckoutSessionCollectedInformationTaxIDTypeTHVAT    CheckoutSessionCollectedInformationTaxIDType = "th_vat"
	CheckoutSessionCollectedInformationTaxIDTypeTjTin    CheckoutSessionCollectedInformationTaxIDType = "tj_tin"
	CheckoutSessionCollectedInformationTaxIDTypeTRTIN    CheckoutSessionCollectedInformationTaxIDType = "tr_tin"
	CheckoutSessionCollectedInformationTaxIDTypeTtBir    CheckoutSessionCollectedInformationTaxIDType = "tt_bir"
	CheckoutSessionCollectedInformationTaxIDTypeTtVAT    CheckoutSessionCollectedInformationTaxIDType = "tt_vat"
	CheckoutSessionCollectedInformationTaxIDTypeTWVAT    CheckoutSessionCollectedInformationTaxIDType = "tw_vat"
	CheckoutSessionCollectedInformationTaxIDTypeTzVAT    CheckoutSessionCollectedInformationTaxIDType = "tz_vat"
	CheckoutSessionCollectedInformationTaxIDTypeUAVAT    CheckoutSessionCollectedInformationTaxIDType = "ua_vat"
	CheckoutSessionCollectedInformationTaxIDTypeUgTin    CheckoutSessionCollectedInformationTaxIDType = "ug_tin"
	CheckoutSessionCollectedInformationTaxIDTypeUnknown  CheckoutSessionCollectedInformationTaxIDType = "unknown"
	CheckoutSessionCollectedInformationTaxIDTypeUSEIN    CheckoutSessionCollectedInformationTaxIDType = "us_ein"
	CheckoutSessionCollectedInformationTaxIDTypeUYRUC    CheckoutSessionCollectedInformationTaxIDType = "uy_ruc"
	CheckoutSessionCollectedInformationTaxIDTypeUzTin    CheckoutSessionCollectedInformationTaxIDType = "uz_tin"
	CheckoutSessionCollectedInformationTaxIDTypeUzVAT    CheckoutSessionCollectedInformationTaxIDType = "uz_vat"
	CheckoutSessionCollectedInformationTaxIDTypeVERIF    CheckoutSessionCollectedInformationTaxIDType = "ve_rif"
	CheckoutSessionCollectedInformationTaxIDTypeVNTIN    CheckoutSessionCollectedInformationTaxIDType = "vn_tin"
	CheckoutSessionCollectedInformationTaxIDTypeZAVAT    CheckoutSessionCollectedInformationTaxIDType = "za_vat"
	CheckoutSessionCollectedInformationTaxIDTypeZmTin    CheckoutSessionCollectedInformationTaxIDType = "zm_tin"
	CheckoutSessionCollectedInformationTaxIDTypeZwTin    CheckoutSessionCollectedInformationTaxIDType = "zw_tin"
)

// If `opt_in`, the customer consents to receiving promotional communications
// from the merchant about this Checkout Session.
type CheckoutSessionConsentPromotions string

// List of values that CheckoutSessionConsentPromotions can take
const (
	CheckoutSessionConsentPromotionsOptIn  CheckoutSessionConsentPromotions = "opt_in"
	CheckoutSessionConsentPromotionsOptOut CheckoutSessionConsentPromotions = "opt_out"
)

// If `accepted`, the customer in this Checkout Session has agreed to the merchant's terms of service.
type CheckoutSessionConsentTermsOfService string

// List of values that CheckoutSessionConsentTermsOfService can take
const (
	CheckoutSessionConsentTermsOfServiceAccepted CheckoutSessionConsentTermsOfService = "accepted"
)

// Determines the position and visibility of the payment method reuse agreement in the UI. When set to `auto`, Stripe's defaults will be used.
//
// When set to `hidden`, the payment method reuse agreement text will always be hidden in the UI.
type CheckoutSessionConsentCollectionPaymentMethodReuseAgreementPosition string

// List of values that CheckoutSessionConsentCollectionPaymentMethodReuseAgreementPosition can take
const (
	CheckoutSessionConsentCollectionPaymentMethodReuseAgreementPositionAuto   CheckoutSessionConsentCollectionPaymentMethodReuseAgreementPosition = "auto"
	CheckoutSessionConsentCollectionPaymentMethodReuseAgreementPositionHidden CheckoutSessionConsentCollectionPaymentMethodReuseAgreementPosition = "hidden"
)

// If set to `auto`, enables the collection of customer consent for promotional communications. The Checkout
// Session will determine whether to display an option to opt into promotional communication
// from the merchant depending on the customer's locale. Only available to US merchants and US customers.
type CheckoutSessionConsentCollectionPromotions string

// List of values that CheckoutSessionConsentCollectionPromotions can take
const (
	CheckoutSessionConsentCollectionPromotionsAuto CheckoutSessionConsentCollectionPromotions = "auto"
	CheckoutSessionConsentCollectionPromotionsNone CheckoutSessionConsentCollectionPromotions = "none"
)

// If set to `required`, it requires customers to accept the terms of service before being able to pay.
type CheckoutSessionConsentCollectionTermsOfService string

// List of values that CheckoutSessionConsentCollectionTermsOfService can take
const (
	CheckoutSessionConsentCollectionTermsOfServiceNone     CheckoutSessionConsentCollectionTermsOfService = "none"
	CheckoutSessionConsentCollectionTermsOfServiceRequired CheckoutSessionConsentCollectionTermsOfService = "required"
)

// Indicates whether this payment method can be shown again to its customer in a checkout flow.
type CheckoutSessionCurrentAttemptPaymentMethodDetailsAllowRedisplay string

// List of values that CheckoutSessionCurrentAttemptPaymentMethodDetailsAllowRedisplay can take
const (
	CheckoutSessionCurrentAttemptPaymentMethodDetailsAllowRedisplayAlways      CheckoutSessionCurrentAttemptPaymentMethodDetailsAllowRedisplay = "always"
	CheckoutSessionCurrentAttemptPaymentMethodDetailsAllowRedisplayLimited     CheckoutSessionCurrentAttemptPaymentMethodDetailsAllowRedisplay = "limited"
	CheckoutSessionCurrentAttemptPaymentMethodDetailsAllowRedisplayUnspecified CheckoutSessionCurrentAttemptPaymentMethodDetailsAllowRedisplay = "unspecified"
)

// Card funding type. Can be `credit`, `debit`, `prepaid`, or `unknown`.
type CheckoutSessionCurrentAttemptPaymentMethodDetailsCardFunding string

// List of values that CheckoutSessionCurrentAttemptPaymentMethodDetailsCardFunding can take
const (
	CheckoutSessionCurrentAttemptPaymentMethodDetailsCardFundingCredit  CheckoutSessionCurrentAttemptPaymentMethodDetailsCardFunding = "credit"
	CheckoutSessionCurrentAttemptPaymentMethodDetailsCardFundingDebit   CheckoutSessionCurrentAttemptPaymentMethodDetailsCardFunding = "debit"
	CheckoutSessionCurrentAttemptPaymentMethodDetailsCardFundingPrepaid CheckoutSessionCurrentAttemptPaymentMethodDetailsCardFunding = "prepaid"
	CheckoutSessionCurrentAttemptPaymentMethodDetailsCardFundingUnknown CheckoutSessionCurrentAttemptPaymentMethodDetailsCardFunding = "unknown"
)

// The type of the wallet, one of `amex_express_checkout`, `apple_pay`, `google_pay`, `masterpass`, `samsung_pay`, `visa_checkout`, `meta_pay`, or `link`.
type CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletType string

// List of values that CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletType can take
const (
	CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletTypeAmexExpressCheckout CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletType = "amex_express_checkout"
	CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletTypeApplePay            CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletType = "apple_pay"
	CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletTypeGooglePay           CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletType = "google_pay"
	CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletTypeLink                CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletType = "link"
	CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletTypeMasterpass          CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletType = "masterpass"
	CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletTypeMetaPay             CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletType = "meta_pay"
	CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletTypeSamsungPay          CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletType = "samsung_pay"
	CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletTypeVisaCheckout        CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletType = "visa_checkout"
)

// The type of the label.
type CheckoutSessionCustomFieldLabelType string

// List of values that CheckoutSessionCustomFieldLabelType can take
const (
	CheckoutSessionCustomFieldLabelTypeCustom CheckoutSessionCustomFieldLabelType = "custom"
)

// The type of the field.
type CheckoutSessionCustomFieldType string

// List of values that CheckoutSessionCustomFieldType can take
const (
	CheckoutSessionCustomFieldTypeDropdown CheckoutSessionCustomFieldType = "dropdown"
	CheckoutSessionCustomFieldTypeNumeric  CheckoutSessionCustomFieldType = "numeric"
	CheckoutSessionCustomFieldTypeText     CheckoutSessionCustomFieldType = "text"
)

// Configure whether a Checkout Session creates a Customer when the Checkout Session completes.
type CheckoutSessionCustomerCreation string

// List of values that CheckoutSessionCustomerCreation can take
const (
	CheckoutSessionCustomerCreationAlways     CheckoutSessionCustomerCreation = "always"
	CheckoutSessionCustomerCreationIfRequired CheckoutSessionCustomerCreation = "if_required"
)

// The customer's tax exempt status after a completed Checkout Session.
type CheckoutSessionCustomerDetailsTaxExempt string

// List of values that CheckoutSessionCustomerDetailsTaxExempt can take
const (
	CheckoutSessionCustomerDetailsTaxExemptExempt  CheckoutSessionCustomerDetailsTaxExempt = "exempt"
	CheckoutSessionCustomerDetailsTaxExemptNone    CheckoutSessionCustomerDetailsTaxExempt = "none"
	CheckoutSessionCustomerDetailsTaxExemptReverse CheckoutSessionCustomerDetailsTaxExempt = "reverse"
)

// The type of the tax ID, one of `ad_nrt`, `ar_cuit`, `eu_vat`, `bo_tin`, `br_cnpj`, `br_cpf`, `cn_tin`, `co_nit`, `cr_tin`, `do_rcn`, `ec_ruc`, `eu_oss_vat`, `hr_oib`, `pe_ruc`, `ro_tin`, `rs_pib`, `sv_nit`, `uy_ruc`, `ve_rif`, `vn_tin`, `gb_vat`, `nz_gst`, `au_abn`, `au_arn`, `in_gst`, `no_vat`, `no_voec`, `za_vat`, `ch_vat`, `mx_rfc`, `sg_uen`, `ru_inn`, `ru_kpp`, `ca_bn`, `hk_br`, `es_cif`, `pl_nip`, `it_cf`, `fo_vat`, `gi_tin`, `py_ruc`, `tw_vat`, `th_vat`, `jp_cn`, `jp_rn`, `jp_trn`, `li_uid`, `li_vat`, `lk_vat`, `my_itn`, `us_ein`, `kr_brn`, `ca_qst`, `ca_gst_hst`, `ca_pst_bc`, `ca_pst_mb`, `ca_pst_sk`, `my_sst`, `sg_gst`, `ae_trn`, `cl_tin`, `sa_vat`, `id_npwp`, `my_frp`, `il_vat`, `ge_vat`, `ua_vat`, `is_vat`, `bg_uic`, `hu_tin`, `si_tin`, `ke_pin`, `tr_tin`, `eg_tin`, `ph_tin`, `al_tin`, `bh_vat`, `kz_bin`, `ng_tin`, `om_vat`, `de_stn`, `ch_uid`, `tz_vat`, `uz_vat`, `uz_tin`, `md_vat`, `ma_vat`, `by_tin`, `ao_tin`, `bs_tin`, `bb_tin`, `cd_nif`, `mr_nif`, `me_pib`, `zw_tin`, `ba_tin`, `gn_nif`, `mk_vat`, `sr_fin`, `sn_ninea`, `am_tin`, `np_pan`, `tj_tin`, `ug_tin`, `zm_tin`, `kh_tin`, `aw_tin`, `az_tin`, `bd_bin`, `au_acn`, `nz_bn`, `pt_nif`, `cz_dic`, `fr_siret`, `fr_siren`, `fr_spi`, `sm_coe`, `tt_vat`, `tt_bir`, `mu_vat`, `mz_nuit`, `au_wpn`, `md_cf`, `is_kt`, `bj_ifu`, `et_tin`, `kg_tin`, `la_tin`, `cm_niu`, `cv_nif`, `bf_ifu`, `ic_nif`, `gh_tin`, `bw_vat`, `ci_vat`, or `unknown`
type CheckoutSessionCustomerDetailsTaxIDType string

// List of values that CheckoutSessionCustomerDetailsTaxIDType can take
const (
	CheckoutSessionCustomerDetailsTaxIDTypeADNRT    CheckoutSessionCustomerDetailsTaxIDType = "ad_nrt"
	CheckoutSessionCustomerDetailsTaxIDTypeAETRN    CheckoutSessionCustomerDetailsTaxIDType = "ae_trn"
	CheckoutSessionCustomerDetailsTaxIDTypeAlTin    CheckoutSessionCustomerDetailsTaxIDType = "al_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeAmTin    CheckoutSessionCustomerDetailsTaxIDType = "am_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeAoTin    CheckoutSessionCustomerDetailsTaxIDType = "ao_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeARCUIT   CheckoutSessionCustomerDetailsTaxIDType = "ar_cuit"
	CheckoutSessionCustomerDetailsTaxIDTypeAUABN    CheckoutSessionCustomerDetailsTaxIDType = "au_abn"
	CheckoutSessionCustomerDetailsTaxIDTypeAuAcn    CheckoutSessionCustomerDetailsTaxIDType = "au_acn"
	CheckoutSessionCustomerDetailsTaxIDTypeAUARN    CheckoutSessionCustomerDetailsTaxIDType = "au_arn"
	CheckoutSessionCustomerDetailsTaxIDTypeAuWpn    CheckoutSessionCustomerDetailsTaxIDType = "au_wpn"
	CheckoutSessionCustomerDetailsTaxIDTypeAwTin    CheckoutSessionCustomerDetailsTaxIDType = "aw_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeAzTin    CheckoutSessionCustomerDetailsTaxIDType = "az_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeBaTin    CheckoutSessionCustomerDetailsTaxIDType = "ba_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeBbTin    CheckoutSessionCustomerDetailsTaxIDType = "bb_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeBdBin    CheckoutSessionCustomerDetailsTaxIDType = "bd_bin"
	CheckoutSessionCustomerDetailsTaxIDTypeBfIfu    CheckoutSessionCustomerDetailsTaxIDType = "bf_ifu"
	CheckoutSessionCustomerDetailsTaxIDTypeBGUIC    CheckoutSessionCustomerDetailsTaxIDType = "bg_uic"
	CheckoutSessionCustomerDetailsTaxIDTypeBhVAT    CheckoutSessionCustomerDetailsTaxIDType = "bh_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeBjIfu    CheckoutSessionCustomerDetailsTaxIDType = "bj_ifu"
	CheckoutSessionCustomerDetailsTaxIDTypeBOTIN    CheckoutSessionCustomerDetailsTaxIDType = "bo_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeBRCNPJ   CheckoutSessionCustomerDetailsTaxIDType = "br_cnpj"
	CheckoutSessionCustomerDetailsTaxIDTypeBRCPF    CheckoutSessionCustomerDetailsTaxIDType = "br_cpf"
	CheckoutSessionCustomerDetailsTaxIDTypeBsTin    CheckoutSessionCustomerDetailsTaxIDType = "bs_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeBwVAT    CheckoutSessionCustomerDetailsTaxIDType = "bw_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeByTin    CheckoutSessionCustomerDetailsTaxIDType = "by_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeCABN     CheckoutSessionCustomerDetailsTaxIDType = "ca_bn"
	CheckoutSessionCustomerDetailsTaxIDTypeCAGSTHST CheckoutSessionCustomerDetailsTaxIDType = "ca_gst_hst"
	CheckoutSessionCustomerDetailsTaxIDTypeCAPSTBC  CheckoutSessionCustomerDetailsTaxIDType = "ca_pst_bc"
	CheckoutSessionCustomerDetailsTaxIDTypeCAPSTMB  CheckoutSessionCustomerDetailsTaxIDType = "ca_pst_mb"
	CheckoutSessionCustomerDetailsTaxIDTypeCAPSTSK  CheckoutSessionCustomerDetailsTaxIDType = "ca_pst_sk"
	CheckoutSessionCustomerDetailsTaxIDTypeCAQST    CheckoutSessionCustomerDetailsTaxIDType = "ca_qst"
	CheckoutSessionCustomerDetailsTaxIDTypeCdNif    CheckoutSessionCustomerDetailsTaxIDType = "cd_nif"
	CheckoutSessionCustomerDetailsTaxIDTypeCHUID    CheckoutSessionCustomerDetailsTaxIDType = "ch_uid"
	CheckoutSessionCustomerDetailsTaxIDTypeCHVAT    CheckoutSessionCustomerDetailsTaxIDType = "ch_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeCiVAT    CheckoutSessionCustomerDetailsTaxIDType = "ci_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeCLTIN    CheckoutSessionCustomerDetailsTaxIDType = "cl_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeCmNiu    CheckoutSessionCustomerDetailsTaxIDType = "cm_niu"
	CheckoutSessionCustomerDetailsTaxIDTypeCNTIN    CheckoutSessionCustomerDetailsTaxIDType = "cn_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeCONIT    CheckoutSessionCustomerDetailsTaxIDType = "co_nit"
	CheckoutSessionCustomerDetailsTaxIDTypeCRTIN    CheckoutSessionCustomerDetailsTaxIDType = "cr_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeCvNif    CheckoutSessionCustomerDetailsTaxIDType = "cv_nif"
	CheckoutSessionCustomerDetailsTaxIDTypeCzDic    CheckoutSessionCustomerDetailsTaxIDType = "cz_dic"
	CheckoutSessionCustomerDetailsTaxIDTypeDEStn    CheckoutSessionCustomerDetailsTaxIDType = "de_stn"
	CheckoutSessionCustomerDetailsTaxIDTypeDORCN    CheckoutSessionCustomerDetailsTaxIDType = "do_rcn"
	CheckoutSessionCustomerDetailsTaxIDTypeECRUC    CheckoutSessionCustomerDetailsTaxIDType = "ec_ruc"
	CheckoutSessionCustomerDetailsTaxIDTypeEGTIN    CheckoutSessionCustomerDetailsTaxIDType = "eg_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeESCIF    CheckoutSessionCustomerDetailsTaxIDType = "es_cif"
	CheckoutSessionCustomerDetailsTaxIDTypeETTin    CheckoutSessionCustomerDetailsTaxIDType = "et_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeEUOSSVAT CheckoutSessionCustomerDetailsTaxIDType = "eu_oss_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeEUVAT    CheckoutSessionCustomerDetailsTaxIDType = "eu_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeFoVAT    CheckoutSessionCustomerDetailsTaxIDType = "fo_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeFRSiren  CheckoutSessionCustomerDetailsTaxIDType = "fr_siren"
	CheckoutSessionCustomerDetailsTaxIDTypeFRSiret  CheckoutSessionCustomerDetailsTaxIDType = "fr_siret"
	CheckoutSessionCustomerDetailsTaxIDTypeFRSpi    CheckoutSessionCustomerDetailsTaxIDType = "fr_spi"
	CheckoutSessionCustomerDetailsTaxIDTypeGBVAT    CheckoutSessionCustomerDetailsTaxIDType = "gb_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeGEVAT    CheckoutSessionCustomerDetailsTaxIDType = "ge_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeGhTin    CheckoutSessionCustomerDetailsTaxIDType = "gh_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeGiTin    CheckoutSessionCustomerDetailsTaxIDType = "gi_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeGnNif    CheckoutSessionCustomerDetailsTaxIDType = "gn_nif"
	CheckoutSessionCustomerDetailsTaxIDTypeHKBR     CheckoutSessionCustomerDetailsTaxIDType = "hk_br"
	CheckoutSessionCustomerDetailsTaxIDTypeHROIB    CheckoutSessionCustomerDetailsTaxIDType = "hr_oib"
	CheckoutSessionCustomerDetailsTaxIDTypeHUTIN    CheckoutSessionCustomerDetailsTaxIDType = "hu_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeIcNif    CheckoutSessionCustomerDetailsTaxIDType = "ic_nif"
	CheckoutSessionCustomerDetailsTaxIDTypeIDNPWP   CheckoutSessionCustomerDetailsTaxIDType = "id_npwp"
	CheckoutSessionCustomerDetailsTaxIDTypeILVAT    CheckoutSessionCustomerDetailsTaxIDType = "il_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeINGST    CheckoutSessionCustomerDetailsTaxIDType = "in_gst"
	CheckoutSessionCustomerDetailsTaxIDTypeIsKt     CheckoutSessionCustomerDetailsTaxIDType = "is_kt"
	CheckoutSessionCustomerDetailsTaxIDTypeISVAT    CheckoutSessionCustomerDetailsTaxIDType = "is_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeITCf     CheckoutSessionCustomerDetailsTaxIDType = "it_cf"
	CheckoutSessionCustomerDetailsTaxIDTypeJPCN     CheckoutSessionCustomerDetailsTaxIDType = "jp_cn"
	CheckoutSessionCustomerDetailsTaxIDTypeJPRN     CheckoutSessionCustomerDetailsTaxIDType = "jp_rn"
	CheckoutSessionCustomerDetailsTaxIDTypeJPTRN    CheckoutSessionCustomerDetailsTaxIDType = "jp_trn"
	CheckoutSessionCustomerDetailsTaxIDTypeKEPIN    CheckoutSessionCustomerDetailsTaxIDType = "ke_pin"
	CheckoutSessionCustomerDetailsTaxIDTypeKgTin    CheckoutSessionCustomerDetailsTaxIDType = "kg_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeKhTin    CheckoutSessionCustomerDetailsTaxIDType = "kh_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeKRBRN    CheckoutSessionCustomerDetailsTaxIDType = "kr_brn"
	CheckoutSessionCustomerDetailsTaxIDTypeKzBin    CheckoutSessionCustomerDetailsTaxIDType = "kz_bin"
	CheckoutSessionCustomerDetailsTaxIDTypeLaTin    CheckoutSessionCustomerDetailsTaxIDType = "la_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeLIUID    CheckoutSessionCustomerDetailsTaxIDType = "li_uid"
	CheckoutSessionCustomerDetailsTaxIDTypeLiVAT    CheckoutSessionCustomerDetailsTaxIDType = "li_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeLkVAT    CheckoutSessionCustomerDetailsTaxIDType = "lk_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeMaVAT    CheckoutSessionCustomerDetailsTaxIDType = "ma_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeMdCf     CheckoutSessionCustomerDetailsTaxIDType = "md_cf"
	CheckoutSessionCustomerDetailsTaxIDTypeMdVAT    CheckoutSessionCustomerDetailsTaxIDType = "md_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeMePib    CheckoutSessionCustomerDetailsTaxIDType = "me_pib"
	CheckoutSessionCustomerDetailsTaxIDTypeMkVAT    CheckoutSessionCustomerDetailsTaxIDType = "mk_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeMrNif    CheckoutSessionCustomerDetailsTaxIDType = "mr_nif"
	CheckoutSessionCustomerDetailsTaxIDTypeMuVAT    CheckoutSessionCustomerDetailsTaxIDType = "mu_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeMXRFC    CheckoutSessionCustomerDetailsTaxIDType = "mx_rfc"
	CheckoutSessionCustomerDetailsTaxIDTypeMYFRP    CheckoutSessionCustomerDetailsTaxIDType = "my_frp"
	CheckoutSessionCustomerDetailsTaxIDTypeMYITN    CheckoutSessionCustomerDetailsTaxIDType = "my_itn"
	CheckoutSessionCustomerDetailsTaxIDTypeMYSST    CheckoutSessionCustomerDetailsTaxIDType = "my_sst"
	CheckoutSessionCustomerDetailsTaxIDTypeMzNuit   CheckoutSessionCustomerDetailsTaxIDType = "mz_nuit"
	CheckoutSessionCustomerDetailsTaxIDTypeNgTin    CheckoutSessionCustomerDetailsTaxIDType = "ng_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeNOVAT    CheckoutSessionCustomerDetailsTaxIDType = "no_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeNOVOEC   CheckoutSessionCustomerDetailsTaxIDType = "no_voec"
	CheckoutSessionCustomerDetailsTaxIDTypeNpPan    CheckoutSessionCustomerDetailsTaxIDType = "np_pan"
	CheckoutSessionCustomerDetailsTaxIDTypeNzBn     CheckoutSessionCustomerDetailsTaxIDType = "nz_bn"
	CheckoutSessionCustomerDetailsTaxIDTypeNZGST    CheckoutSessionCustomerDetailsTaxIDType = "nz_gst"
	CheckoutSessionCustomerDetailsTaxIDTypeOmVAT    CheckoutSessionCustomerDetailsTaxIDType = "om_vat"
	CheckoutSessionCustomerDetailsTaxIDTypePERUC    CheckoutSessionCustomerDetailsTaxIDType = "pe_ruc"
	CheckoutSessionCustomerDetailsTaxIDTypePHTIN    CheckoutSessionCustomerDetailsTaxIDType = "ph_tin"
	CheckoutSessionCustomerDetailsTaxIDTypePLNip    CheckoutSessionCustomerDetailsTaxIDType = "pl_nip"
	CheckoutSessionCustomerDetailsTaxIDTypePTNif    CheckoutSessionCustomerDetailsTaxIDType = "pt_nif"
	CheckoutSessionCustomerDetailsTaxIDTypePyRuc    CheckoutSessionCustomerDetailsTaxIDType = "py_ruc"
	CheckoutSessionCustomerDetailsTaxIDTypeROTIN    CheckoutSessionCustomerDetailsTaxIDType = "ro_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeRSPIB    CheckoutSessionCustomerDetailsTaxIDType = "rs_pib"
	CheckoutSessionCustomerDetailsTaxIDTypeRUINN    CheckoutSessionCustomerDetailsTaxIDType = "ru_inn"
	CheckoutSessionCustomerDetailsTaxIDTypeRUKPP    CheckoutSessionCustomerDetailsTaxIDType = "ru_kpp"
	CheckoutSessionCustomerDetailsTaxIDTypeSAVAT    CheckoutSessionCustomerDetailsTaxIDType = "sa_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeSGGST    CheckoutSessionCustomerDetailsTaxIDType = "sg_gst"
	CheckoutSessionCustomerDetailsTaxIDTypeSGUEN    CheckoutSessionCustomerDetailsTaxIDType = "sg_uen"
	CheckoutSessionCustomerDetailsTaxIDTypeSITIN    CheckoutSessionCustomerDetailsTaxIDType = "si_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeSmCoe    CheckoutSessionCustomerDetailsTaxIDType = "sm_coe"
	CheckoutSessionCustomerDetailsTaxIDTypeSnNinea  CheckoutSessionCustomerDetailsTaxIDType = "sn_ninea"
	CheckoutSessionCustomerDetailsTaxIDTypeSrFin    CheckoutSessionCustomerDetailsTaxIDType = "sr_fin"
	CheckoutSessionCustomerDetailsTaxIDTypeSVNIT    CheckoutSessionCustomerDetailsTaxIDType = "sv_nit"
	CheckoutSessionCustomerDetailsTaxIDTypeTHVAT    CheckoutSessionCustomerDetailsTaxIDType = "th_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeTjTin    CheckoutSessionCustomerDetailsTaxIDType = "tj_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeTRTIN    CheckoutSessionCustomerDetailsTaxIDType = "tr_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeTtBir    CheckoutSessionCustomerDetailsTaxIDType = "tt_bir"
	CheckoutSessionCustomerDetailsTaxIDTypeTtVAT    CheckoutSessionCustomerDetailsTaxIDType = "tt_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeTWVAT    CheckoutSessionCustomerDetailsTaxIDType = "tw_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeTzVAT    CheckoutSessionCustomerDetailsTaxIDType = "tz_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeUAVAT    CheckoutSessionCustomerDetailsTaxIDType = "ua_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeUgTin    CheckoutSessionCustomerDetailsTaxIDType = "ug_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeUnknown  CheckoutSessionCustomerDetailsTaxIDType = "unknown"
	CheckoutSessionCustomerDetailsTaxIDTypeUSEIN    CheckoutSessionCustomerDetailsTaxIDType = "us_ein"
	CheckoutSessionCustomerDetailsTaxIDTypeUYRUC    CheckoutSessionCustomerDetailsTaxIDType = "uy_ruc"
	CheckoutSessionCustomerDetailsTaxIDTypeUzTin    CheckoutSessionCustomerDetailsTaxIDType = "uz_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeUzVAT    CheckoutSessionCustomerDetailsTaxIDType = "uz_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeVERIF    CheckoutSessionCustomerDetailsTaxIDType = "ve_rif"
	CheckoutSessionCustomerDetailsTaxIDTypeVNTIN    CheckoutSessionCustomerDetailsTaxIDType = "vn_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeZAVAT    CheckoutSessionCustomerDetailsTaxIDType = "za_vat"
	CheckoutSessionCustomerDetailsTaxIDTypeZmTin    CheckoutSessionCustomerDetailsTaxIDType = "zm_tin"
	CheckoutSessionCustomerDetailsTaxIDTypeZwTin    CheckoutSessionCustomerDetailsTaxIDType = "zw_tin"
)

// Type of the account referenced.
type CheckoutSessionInvoiceCreationInvoiceDataIssuerType string

// List of values that CheckoutSessionInvoiceCreationInvoiceDataIssuerType can take
const (
	CheckoutSessionInvoiceCreationInvoiceDataIssuerTypeAccount     CheckoutSessionInvoiceCreationInvoiceDataIssuerType = "account"
	CheckoutSessionInvoiceCreationInvoiceDataIssuerTypeApplication CheckoutSessionInvoiceCreationInvoiceDataIssuerType = "application"
	CheckoutSessionInvoiceCreationInvoiceDataIssuerTypeSelf        CheckoutSessionInvoiceCreationInvoiceDataIssuerType = "self"
)

// Specifies whether the price is considered inclusive or exclusive of taxes. When omitted and automatic tax is enabled, uses `tax_settings.defaults.tax_behavior`. If no default is set, the request returns an error.
type CheckoutSessionItemMetronomeCommitPriceConfigurationTaxBehavior string

// List of values that CheckoutSessionItemMetronomeCommitPriceConfigurationTaxBehavior can take
const (
	CheckoutSessionItemMetronomeCommitPriceConfigurationTaxBehaviorExclusive CheckoutSessionItemMetronomeCommitPriceConfigurationTaxBehavior = "exclusive"
	CheckoutSessionItemMetronomeCommitPriceConfigurationTaxBehaviorInclusive CheckoutSessionItemMetronomeCommitPriceConfigurationTaxBehavior = "inclusive"
)

// Specifies invoicing frequency. Either `day`, `week`, `month` or `year`.
type CheckoutSessionItemSubscriptionPendingInvoiceItemIntervalInterval string

// List of values that CheckoutSessionItemSubscriptionPendingInvoiceItemIntervalInterval can take
const (
	CheckoutSessionItemSubscriptionPendingInvoiceItemIntervalIntervalDay   CheckoutSessionItemSubscriptionPendingInvoiceItemIntervalInterval = "day"
	CheckoutSessionItemSubscriptionPendingInvoiceItemIntervalIntervalMonth CheckoutSessionItemSubscriptionPendingInvoiceItemIntervalInterval = "month"
	CheckoutSessionItemSubscriptionPendingInvoiceItemIntervalIntervalWeek  CheckoutSessionItemSubscriptionPendingInvoiceItemIntervalInterval = "week"
	CheckoutSessionItemSubscriptionPendingInvoiceItemIntervalIntervalYear  CheckoutSessionItemSubscriptionPendingInvoiceItemIntervalInterval = "year"
)

// Determines how to handle prorations when the subscription is updated.
type CheckoutSessionItemSubscriptionProrationBehavior string

// List of values that CheckoutSessionItemSubscriptionProrationBehavior can take
const (
	CheckoutSessionItemSubscriptionProrationBehaviorCreateProrations CheckoutSessionItemSubscriptionProrationBehavior = "create_prorations"
	CheckoutSessionItemSubscriptionProrationBehaviorNone             CheckoutSessionItemSubscriptionProrationBehavior = "none"
)

// Indicates how the subscription's billing cycle anchor is reset when a trial ends. If not set, the default is `now`.
type CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorBillingCycleAnchor string

// List of values that CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorBillingCycleAnchor can take
const (
	CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorBillingCycleAnchorNow       CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorBillingCycleAnchor = "now"
	CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorBillingCycleAnchorUnchanged CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorBillingCycleAnchor = "unchanged"
)

// Indicates how the subscription should change when the trial ends if the user did not provide a payment method.
type CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorMissingPaymentMethod string

// List of values that CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorMissingPaymentMethod can take
const (
	CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorMissingPaymentMethodCancel        CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorMissingPaymentMethod = "cancel"
	CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorMissingPaymentMethodCreateInvoice CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorMissingPaymentMethod = "create_invoice"
	CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorMissingPaymentMethodPause         CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorMissingPaymentMethod = "pause"
)

// The type of the item.
type CheckoutSessionItemType string

// List of values that CheckoutSessionItemType can take
const (
	CheckoutSessionItemTypeMetronomeCommit CheckoutSessionItemType = "metronome_commit"
	CheckoutSessionItemTypeOneTimePrice    CheckoutSessionItemType = "one_time_price"
	CheckoutSessionItemTypeSubscription    CheckoutSessionItemType = "subscription"
)

// The mode of the Checkout Session.
type CheckoutSessionMode string

// List of values that CheckoutSessionMode can take
const (
	CheckoutSessionModePayment      CheckoutSessionMode = "payment"
	CheckoutSessionModeSetup        CheckoutSessionMode = "setup"
	CheckoutSessionModeSubscription CheckoutSessionMode = "subscription"
)

// Where the user is coming from. This informs the optimizations that are applied to the session.
type CheckoutSessionOriginContext string

// List of values that CheckoutSessionOriginContext can take
const (
	CheckoutSessionOriginContextMobileApp CheckoutSessionOriginContext = "mobile_app"
	CheckoutSessionOriginContextWeb       CheckoutSessionOriginContext = "web"
)

// Configure whether a Checkout Session should collect a payment method. Can only be set in `subscription` mode. Defaults to `always`.
type CheckoutSessionPaymentMethodCollection string

// List of values that CheckoutSessionPaymentMethodCollection can take
const (
	CheckoutSessionPaymentMethodCollectionAlways     CheckoutSessionPaymentMethodCollection = "always"
	CheckoutSessionPaymentMethodCollectionAuto       CheckoutSessionPaymentMethodCollection = "auto"
	CheckoutSessionPaymentMethodCollectionIfRequired CheckoutSessionPaymentMethodCollection = "if_required"
)

// List of Stripe products where this mandate can be selected automatically. Returned when the Session is in `setup` mode.
type CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsDefaultFor string

// List of values that CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsDefaultFor can take
const (
	CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsDefaultForInvoice      CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsDefaultFor = "invoice"
	CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsDefaultForSubscription CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsDefaultFor = "subscription"
)

// Payment schedule for the mandate.
type CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule string

// List of values that CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule can take
const (
	CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsPaymentScheduleCombined CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule = "combined"
	CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsPaymentScheduleInterval CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule = "interval"
	CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsPaymentScheduleSporadic CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule = "sporadic"
)

// Transaction type of the mandate.
type CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsTransactionType string

// List of values that CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsTransactionType can take
const (
	CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsTransactionTypeBusiness    CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsTransactionType = "business"
	CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsTransactionTypeBuyerChoice CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsTransactionType = "buyer_choice"
	CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsTransactionTypePersonal    CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsTransactionType = "personal"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsACSSDebitSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsACSSDebitSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsACSSDebitSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsACSSDebitSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsACSSDebitSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsACSSDebitSetupFutureUsage = "off_session"
	CheckoutSessionPaymentMethodOptionsACSSDebitSetupFutureUsageOnSession  CheckoutSessionPaymentMethodOptionsACSSDebitSetupFutureUsage = "on_session"
)

// Bank account verification method. The default value is `automatic`.
type CheckoutSessionPaymentMethodOptionsACSSDebitVerificationMethod string

// List of values that CheckoutSessionPaymentMethodOptionsACSSDebitVerificationMethod can take
const (
	CheckoutSessionPaymentMethodOptionsACSSDebitVerificationMethodAutomatic     CheckoutSessionPaymentMethodOptionsACSSDebitVerificationMethod = "automatic"
	CheckoutSessionPaymentMethodOptionsACSSDebitVerificationMethodInstant       CheckoutSessionPaymentMethodOptionsACSSDebitVerificationMethod = "instant"
	CheckoutSessionPaymentMethodOptionsACSSDebitVerificationMethodMicrodeposits CheckoutSessionPaymentMethodOptionsACSSDebitVerificationMethod = "microdeposits"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsAffirmCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsAffirmCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsAffirmCaptureMethodManual CheckoutSessionPaymentMethodOptionsAffirmCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsAffirmSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsAffirmSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsAffirmSetupFutureUsageNone CheckoutSessionPaymentMethodOptionsAffirmSetupFutureUsage = "none"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsAfterpayClearpayCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsAfterpayClearpayCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsAfterpayClearpayCaptureMethodManual CheckoutSessionPaymentMethodOptionsAfterpayClearpayCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsAfterpayClearpaySetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsAfterpayClearpaySetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsAfterpayClearpaySetupFutureUsageNone CheckoutSessionPaymentMethodOptionsAfterpayClearpaySetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsAlipaySetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsAlipaySetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsAlipaySetupFutureUsageNone CheckoutSessionPaymentMethodOptionsAlipaySetupFutureUsage = "none"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsAlmaCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsAlmaCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsAlmaCaptureMethodManual CheckoutSessionPaymentMethodOptionsAlmaCaptureMethod = "manual"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsAmazonPayCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsAmazonPayCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsAmazonPayCaptureMethodManual CheckoutSessionPaymentMethodOptionsAmazonPayCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsAmazonPaySetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsAmazonPaySetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsAmazonPaySetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsAmazonPaySetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsAmazonPaySetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsAmazonPaySetupFutureUsage = "off_session"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsAUBECSDebitSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsAUBECSDebitSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsAUBECSDebitSetupFutureUsageNone CheckoutSessionPaymentMethodOptionsAUBECSDebitSetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsBACSDebitSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsBACSDebitSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsBACSDebitSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsBACSDebitSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsBACSDebitSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsBACSDebitSetupFutureUsage = "off_session"
	CheckoutSessionPaymentMethodOptionsBACSDebitSetupFutureUsageOnSession  CheckoutSessionPaymentMethodOptionsBACSDebitSetupFutureUsage = "on_session"
)

type CheckoutSessionPaymentMethodOptionsBACSDebitVerificationMethod string

// List of values that CheckoutSessionPaymentMethodOptionsBACSDebitVerificationMethod can take
const (
	CheckoutSessionPaymentMethodOptionsBACSDebitVerificationMethodAutomatic             CheckoutSessionPaymentMethodOptionsBACSDebitVerificationMethod = "automatic"
	CheckoutSessionPaymentMethodOptionsBACSDebitVerificationMethodInstant               CheckoutSessionPaymentMethodOptionsBACSDebitVerificationMethod = "instant"
	CheckoutSessionPaymentMethodOptionsBACSDebitVerificationMethodPayerNameVerification CheckoutSessionPaymentMethodOptionsBACSDebitVerificationMethod = "payer_name_verification"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsBancontactSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsBancontactSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsBancontactSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsBancontactSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsBancontactSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsBancontactSetupFutureUsage = "off_session"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsBillieCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsBillieCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsBillieCaptureMethodManual CheckoutSessionPaymentMethodOptionsBillieCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsBoletoSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsBoletoSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsBoletoSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsBoletoSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsBoletoSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsBoletoSetupFutureUsage = "off_session"
	CheckoutSessionPaymentMethodOptionsBoletoSetupFutureUsageOnSession  CheckoutSessionPaymentMethodOptionsBoletoSetupFutureUsage = "on_session"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsCardCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsCardCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsCardCaptureMethodManual CheckoutSessionPaymentMethodOptionsCardCaptureMethod = "manual"
)

// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
type CheckoutSessionPaymentMethodOptionsCardMandateOptionsAmountType string

// List of values that CheckoutSessionPaymentMethodOptionsCardMandateOptionsAmountType can take
const (
	CheckoutSessionPaymentMethodOptionsCardMandateOptionsAmountTypeFixed   CheckoutSessionPaymentMethodOptionsCardMandateOptionsAmountType = "fixed"
	CheckoutSessionPaymentMethodOptionsCardMandateOptionsAmountTypeMaximum CheckoutSessionPaymentMethodOptionsCardMandateOptionsAmountType = "maximum"
)

// Specifies payment frequency. One of `day`, `week`, `month`, `year`, or `sporadic`.
type CheckoutSessionPaymentMethodOptionsCardMandateOptionsInterval string

// List of values that CheckoutSessionPaymentMethodOptionsCardMandateOptionsInterval can take
const (
	CheckoutSessionPaymentMethodOptionsCardMandateOptionsIntervalDay      CheckoutSessionPaymentMethodOptionsCardMandateOptionsInterval = "day"
	CheckoutSessionPaymentMethodOptionsCardMandateOptionsIntervalMonth    CheckoutSessionPaymentMethodOptionsCardMandateOptionsInterval = "month"
	CheckoutSessionPaymentMethodOptionsCardMandateOptionsIntervalSporadic CheckoutSessionPaymentMethodOptionsCardMandateOptionsInterval = "sporadic"
	CheckoutSessionPaymentMethodOptionsCardMandateOptionsIntervalWeek     CheckoutSessionPaymentMethodOptionsCardMandateOptionsInterval = "week"
	CheckoutSessionPaymentMethodOptionsCardMandateOptionsIntervalYear     CheckoutSessionPaymentMethodOptionsCardMandateOptionsInterval = "year"
)

// Specifies the type of mandates supported. Possible values are `india`.
type CheckoutSessionPaymentMethodOptionsCardMandateOptionsSupportedType string

// List of values that CheckoutSessionPaymentMethodOptionsCardMandateOptionsSupportedType can take
const (
	CheckoutSessionPaymentMethodOptionsCardMandateOptionsSupportedTypeIndia CheckoutSessionPaymentMethodOptionsCardMandateOptionsSupportedType = "india"
)

// Request ability to [capture beyond the standard authorization validity window](https://docs.stripe.com/payments/extended-authorization) for this CheckoutSession.
type CheckoutSessionPaymentMethodOptionsCardRequestDecrementalAuthorization string

// List of values that CheckoutSessionPaymentMethodOptionsCardRequestDecrementalAuthorization can take
const (
	CheckoutSessionPaymentMethodOptionsCardRequestDecrementalAuthorizationIfAvailable CheckoutSessionPaymentMethodOptionsCardRequestDecrementalAuthorization = "if_available"
	CheckoutSessionPaymentMethodOptionsCardRequestDecrementalAuthorizationNever       CheckoutSessionPaymentMethodOptionsCardRequestDecrementalAuthorization = "never"
)

// Request ability to [capture beyond the standard authorization validity window](https://docs.stripe.com/payments/extended-authorization) for this CheckoutSession.
type CheckoutSessionPaymentMethodOptionsCardRequestExtendedAuthorization string

// List of values that CheckoutSessionPaymentMethodOptionsCardRequestExtendedAuthorization can take
const (
	CheckoutSessionPaymentMethodOptionsCardRequestExtendedAuthorizationIfAvailable CheckoutSessionPaymentMethodOptionsCardRequestExtendedAuthorization = "if_available"
	CheckoutSessionPaymentMethodOptionsCardRequestExtendedAuthorizationNever       CheckoutSessionPaymentMethodOptionsCardRequestExtendedAuthorization = "never"
)

// Request ability to [increment the authorization](https://docs.stripe.com/payments/incremental-authorization) for this CheckoutSession.
type CheckoutSessionPaymentMethodOptionsCardRequestIncrementalAuthorization string

// List of values that CheckoutSessionPaymentMethodOptionsCardRequestIncrementalAuthorization can take
const (
	CheckoutSessionPaymentMethodOptionsCardRequestIncrementalAuthorizationIfAvailable CheckoutSessionPaymentMethodOptionsCardRequestIncrementalAuthorization = "if_available"
	CheckoutSessionPaymentMethodOptionsCardRequestIncrementalAuthorizationNever       CheckoutSessionPaymentMethodOptionsCardRequestIncrementalAuthorization = "never"
)

// Request ability to make [multiple captures](https://docs.stripe.com/payments/multicapture) for this CheckoutSession.
type CheckoutSessionPaymentMethodOptionsCardRequestMulticapture string

// List of values that CheckoutSessionPaymentMethodOptionsCardRequestMulticapture can take
const (
	CheckoutSessionPaymentMethodOptionsCardRequestMulticaptureIfAvailable CheckoutSessionPaymentMethodOptionsCardRequestMulticapture = "if_available"
	CheckoutSessionPaymentMethodOptionsCardRequestMulticaptureNever       CheckoutSessionPaymentMethodOptionsCardRequestMulticapture = "never"
)

// Request ability to [overcapture](https://docs.stripe.com/payments/overcapture) for this CheckoutSession.
type CheckoutSessionPaymentMethodOptionsCardRequestOvercapture string

// List of values that CheckoutSessionPaymentMethodOptionsCardRequestOvercapture can take
const (
	CheckoutSessionPaymentMethodOptionsCardRequestOvercaptureIfAvailable CheckoutSessionPaymentMethodOptionsCardRequestOvercapture = "if_available"
	CheckoutSessionPaymentMethodOptionsCardRequestOvercaptureNever       CheckoutSessionPaymentMethodOptionsCardRequestOvercapture = "never"
)

// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. If not provided, this value defaults to `automatic`. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
type CheckoutSessionPaymentMethodOptionsCardRequestThreeDSecure string

// List of values that CheckoutSessionPaymentMethodOptionsCardRequestThreeDSecure can take
const (
	CheckoutSessionPaymentMethodOptionsCardRequestThreeDSecureAny       CheckoutSessionPaymentMethodOptionsCardRequestThreeDSecure = "any"
	CheckoutSessionPaymentMethodOptionsCardRequestThreeDSecureAutomatic CheckoutSessionPaymentMethodOptionsCardRequestThreeDSecure = "automatic"
	CheckoutSessionPaymentMethodOptionsCardRequestThreeDSecureChallenge CheckoutSessionPaymentMethodOptionsCardRequestThreeDSecure = "challenge"
)

// The card brands to block. If a customer enters or selects a card belonging to a blocked brand, they can't complete the payment.
type CheckoutSessionPaymentMethodOptionsCardRestrictionsBrandsBlocked string

// List of values that CheckoutSessionPaymentMethodOptionsCardRestrictionsBrandsBlocked can take
const (
	CheckoutSessionPaymentMethodOptionsCardRestrictionsBrandsBlockedAmericanExpress       CheckoutSessionPaymentMethodOptionsCardRestrictionsBrandsBlocked = "american_express"
	CheckoutSessionPaymentMethodOptionsCardRestrictionsBrandsBlockedDiscoverGlobalNetwork CheckoutSessionPaymentMethodOptionsCardRestrictionsBrandsBlocked = "discover_global_network"
	CheckoutSessionPaymentMethodOptionsCardRestrictionsBrandsBlockedMastercard            CheckoutSessionPaymentMethodOptionsCardRestrictionsBrandsBlocked = "mastercard"
	CheckoutSessionPaymentMethodOptionsCardRestrictionsBrandsBlockedVisa                  CheckoutSessionPaymentMethodOptionsCardRestrictionsBrandsBlocked = "visa"
)

// Card funding types to block for this Checkout Session. Supported values are `credit`, `debit`, and `prepaid`.
type CheckoutSessionPaymentMethodOptionsCardRestrictionsFundingTypesBlocked string

// List of values that CheckoutSessionPaymentMethodOptionsCardRestrictionsFundingTypesBlocked can take
const (
	CheckoutSessionPaymentMethodOptionsCardRestrictionsFundingTypesBlockedCredit  CheckoutSessionPaymentMethodOptionsCardRestrictionsFundingTypesBlocked = "credit"
	CheckoutSessionPaymentMethodOptionsCardRestrictionsFundingTypesBlockedDebit   CheckoutSessionPaymentMethodOptionsCardRestrictionsFundingTypesBlocked = "debit"
	CheckoutSessionPaymentMethodOptionsCardRestrictionsFundingTypesBlockedPrepaid CheckoutSessionPaymentMethodOptionsCardRestrictionsFundingTypesBlocked = "prepaid"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsCardSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsCardSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsCardSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsCardSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsCardSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsCardSetupFutureUsage = "off_session"
	CheckoutSessionPaymentMethodOptionsCardSetupFutureUsageOnSession  CheckoutSessionPaymentMethodOptionsCardSetupFutureUsage = "on_session"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsCashAppCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsCashAppCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsCashAppCaptureMethodManual CheckoutSessionPaymentMethodOptionsCashAppCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsCashAppSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsCashAppSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsCashAppSetupFutureUsageNone CheckoutSessionPaymentMethodOptionsCashAppSetupFutureUsage = "none"
)

// List of address types that should be returned in the financial_addresses response. If not specified, all valid types will be returned.
//
// Permitted values include: `sort_code`, `zengin`, `iban`, or `spei`.
type CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType string

// List of values that CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType can take
const (
	CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypeABA      CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType = "aba"
	CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypeIBAN     CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType = "iban"
	CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypeSEPA     CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType = "sepa"
	CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypeSortCode CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType = "sort_code"
	CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypeSpei     CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType = "spei"
	CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypeSwift    CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType = "swift"
	CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypeZengin   CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType = "zengin"
)

// The bank transfer type that this PaymentIntent is allowed to use for funding Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
type CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferType string

// List of values that CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferType can take
const (
	CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferTypeEUBankTransfer CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferType = "eu_bank_transfer"
	CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferTypeGBBankTransfer CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferType = "gb_bank_transfer"
	CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferTypeJPBankTransfer CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferType = "jp_bank_transfer"
	CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferTypeMXBankTransfer CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferType = "mx_bank_transfer"
	CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferTypeUSBankTransfer CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferType = "us_bank_transfer"
)

// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
type CheckoutSessionPaymentMethodOptionsCustomerBalanceFundingType string

// List of values that CheckoutSessionPaymentMethodOptionsCustomerBalanceFundingType can take
const (
	CheckoutSessionPaymentMethodOptionsCustomerBalanceFundingTypeBankTransfer CheckoutSessionPaymentMethodOptionsCustomerBalanceFundingType = "bank_transfer"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsCustomerBalanceSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsCustomerBalanceSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsCustomerBalanceSetupFutureUsageNone CheckoutSessionPaymentMethodOptionsCustomerBalanceSetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsEPSSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsEPSSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsEPSSetupFutureUsageNone CheckoutSessionPaymentMethodOptionsEPSSetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsFPXSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsFPXSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsFPXSetupFutureUsageNone CheckoutSessionPaymentMethodOptionsFPXSetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsGiropaySetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsGiropaySetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsGiropaySetupFutureUsageNone CheckoutSessionPaymentMethodOptionsGiropaySetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsGrabpaySetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsGrabpaySetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsGrabpaySetupFutureUsageNone CheckoutSessionPaymentMethodOptionsGrabpaySetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsIDEALSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsIDEALSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsIDEALSetupFutureUsageNone CheckoutSessionPaymentMethodOptionsIDEALSetupFutureUsage = "none"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsKakaoPayCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsKakaoPayCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsKakaoPayCaptureMethodManual CheckoutSessionPaymentMethodOptionsKakaoPayCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsKakaoPaySetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsKakaoPaySetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsKakaoPaySetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsKakaoPaySetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsKakaoPaySetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsKakaoPaySetupFutureUsage = "off_session"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsKlarnaCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsKlarnaCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsKlarnaCaptureMethodManual CheckoutSessionPaymentMethodOptionsKlarnaCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsKlarnaSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsKlarnaSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsKlarnaSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsKlarnaSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsKlarnaSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsKlarnaSetupFutureUsage = "off_session"
	CheckoutSessionPaymentMethodOptionsKlarnaSetupFutureUsageOnSession  CheckoutSessionPaymentMethodOptionsKlarnaSetupFutureUsage = "on_session"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsKonbiniSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsKonbiniSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsKonbiniSetupFutureUsageNone CheckoutSessionPaymentMethodOptionsKonbiniSetupFutureUsage = "none"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsKrCardCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsKrCardCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsKrCardCaptureMethodManual CheckoutSessionPaymentMethodOptionsKrCardCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsKrCardSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsKrCardSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsKrCardSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsKrCardSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsKrCardSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsKrCardSetupFutureUsage = "off_session"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsLinkCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsLinkCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsLinkCaptureMethodManual CheckoutSessionPaymentMethodOptionsLinkCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsLinkSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsLinkSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsLinkSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsLinkSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsLinkSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsLinkSetupFutureUsage = "off_session"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsMobilepayCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsMobilepayCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsMobilepayCaptureMethodManual CheckoutSessionPaymentMethodOptionsMobilepayCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsMobilepaySetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsMobilepaySetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsMobilepaySetupFutureUsageNone CheckoutSessionPaymentMethodOptionsMobilepaySetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsMultibancoSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsMultibancoSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsMultibancoSetupFutureUsageNone CheckoutSessionPaymentMethodOptionsMultibancoSetupFutureUsage = "none"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsNaverPayCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsNaverPayCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsNaverPayCaptureMethodManual CheckoutSessionPaymentMethodOptionsNaverPayCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsNaverPaySetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsNaverPaySetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsNaverPaySetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsNaverPaySetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsNaverPaySetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsNaverPaySetupFutureUsage = "off_session"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsOXXOSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsOXXOSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsOXXOSetupFutureUsageNone CheckoutSessionPaymentMethodOptionsOXXOSetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsP24SetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsP24SetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsP24SetupFutureUsageNone CheckoutSessionPaymentMethodOptionsP24SetupFutureUsage = "none"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsPaycoCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsPaycoCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsPaycoCaptureMethodManual CheckoutSessionPaymentMethodOptionsPaycoCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsPaycoSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsPaycoSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsPaycoSetupFutureUsageNone CheckoutSessionPaymentMethodOptionsPaycoSetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsPayNowSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsPayNowSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsPayNowSetupFutureUsageNone CheckoutSessionPaymentMethodOptionsPayNowSetupFutureUsage = "none"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsPaypalCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsPaypalCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsPaypalCaptureMethodManual CheckoutSessionPaymentMethodOptionsPaypalCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsPaypalSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsPaypalSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsPaypalSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsPaypalSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsPaypalSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsPaypalSetupFutureUsage = "off_session"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsPaypaySetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsPaypaySetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsPaypaySetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsPaypaySetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsPaypaySetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsPaypaySetupFutureUsage = "off_session"
)

// The type of amount that will be collected. The amount charged must be exact or up to the value of `amount` param for `fixed` or `maximum` type respectively. Defaults to `maximum`.
type CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsAmountType string

// List of values that CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsAmountType can take
const (
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsAmountTypeFixed   CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsAmountType = "fixed"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsAmountTypeMaximum CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsAmountType = "maximum"
)

// The periodicity at which payments will be collected. Defaults to `adhoc`.
type CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule string

// List of values that CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule can take
const (
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleAdhoc       CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "adhoc"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleAnnual      CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "annual"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleDaily       CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "daily"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleFortnightly CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "fortnightly"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleMonthly     CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "monthly"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleQuarterly   CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "quarterly"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleSemiAnnual  CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "semi_annual"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleWeekly      CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "weekly"
)

// The purpose for which payments are made. Has a default value based on your merchant category code.
type CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurpose string

// List of values that CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurpose can take
const (
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurposeDependantSupport CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurpose = "dependant_support"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurposeGovernment       CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurpose = "government"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurposeLoan             CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurpose = "loan"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurposeMortgage         CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurpose = "mortgage"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurposeOther            CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurpose = "other"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurposePension          CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurpose = "pension"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurposePersonal         CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurpose = "personal"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurposeRetail           CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurpose = "retail"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurposeSalary           CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurpose = "salary"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurposeTax              CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurpose = "tax"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurposeUtility          CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurpose = "utility"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsPaytoSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsPaytoSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsPaytoSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsPaytoSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsPaytoSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsPaytoSetupFutureUsage = "off_session"
)

// Determines if the amount includes the IOF tax.
type CheckoutSessionPaymentMethodOptionsPixAmountIncludesIof string

// List of values that CheckoutSessionPaymentMethodOptionsPixAmountIncludesIof can take
const (
	CheckoutSessionPaymentMethodOptionsPixAmountIncludesIofAlways CheckoutSessionPaymentMethodOptionsPixAmountIncludesIof = "always"
	CheckoutSessionPaymentMethodOptionsPixAmountIncludesIofNever  CheckoutSessionPaymentMethodOptionsPixAmountIncludesIof = "never"
)

// Determines if the amount includes the IOF tax.
type CheckoutSessionPaymentMethodOptionsPixMandateOptionsAmountIncludesIof string

// List of values that CheckoutSessionPaymentMethodOptionsPixMandateOptionsAmountIncludesIof can take
const (
	CheckoutSessionPaymentMethodOptionsPixMandateOptionsAmountIncludesIofAlways CheckoutSessionPaymentMethodOptionsPixMandateOptionsAmountIncludesIof = "always"
	CheckoutSessionPaymentMethodOptionsPixMandateOptionsAmountIncludesIofNever  CheckoutSessionPaymentMethodOptionsPixMandateOptionsAmountIncludesIof = "never"
)

// Type of amount.
type CheckoutSessionPaymentMethodOptionsPixMandateOptionsAmountType string

// List of values that CheckoutSessionPaymentMethodOptionsPixMandateOptionsAmountType can take
const (
	CheckoutSessionPaymentMethodOptionsPixMandateOptionsAmountTypeFixed   CheckoutSessionPaymentMethodOptionsPixMandateOptionsAmountType = "fixed"
	CheckoutSessionPaymentMethodOptionsPixMandateOptionsAmountTypeMaximum CheckoutSessionPaymentMethodOptionsPixMandateOptionsAmountType = "maximum"
)

// Schedule at which the future payments will be charged.
type CheckoutSessionPaymentMethodOptionsPixMandateOptionsPaymentSchedule string

// List of values that CheckoutSessionPaymentMethodOptionsPixMandateOptionsPaymentSchedule can take
const (
	CheckoutSessionPaymentMethodOptionsPixMandateOptionsPaymentScheduleHalfyearly CheckoutSessionPaymentMethodOptionsPixMandateOptionsPaymentSchedule = "halfyearly"
	CheckoutSessionPaymentMethodOptionsPixMandateOptionsPaymentScheduleMonthly    CheckoutSessionPaymentMethodOptionsPixMandateOptionsPaymentSchedule = "monthly"
	CheckoutSessionPaymentMethodOptionsPixMandateOptionsPaymentScheduleQuarterly  CheckoutSessionPaymentMethodOptionsPixMandateOptionsPaymentSchedule = "quarterly"
	CheckoutSessionPaymentMethodOptionsPixMandateOptionsPaymentScheduleWeekly     CheckoutSessionPaymentMethodOptionsPixMandateOptionsPaymentSchedule = "weekly"
	CheckoutSessionPaymentMethodOptionsPixMandateOptionsPaymentScheduleYearly     CheckoutSessionPaymentMethodOptionsPixMandateOptionsPaymentSchedule = "yearly"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsPixSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsPixSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsPixSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsPixSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsPixSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsPixSetupFutureUsage = "off_session"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsRevolutPayCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsRevolutPayCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsRevolutPayCaptureMethodManual CheckoutSessionPaymentMethodOptionsRevolutPayCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsRevolutPaySetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsRevolutPaySetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsRevolutPaySetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsRevolutPaySetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsRevolutPaySetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsRevolutPaySetupFutureUsage = "off_session"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsSamsungPayCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsSamsungPayCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsSamsungPayCaptureMethodManual CheckoutSessionPaymentMethodOptionsSamsungPayCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsSamsungPaySetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsSamsungPaySetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsSamsungPaySetupFutureUsageNone CheckoutSessionPaymentMethodOptionsSamsungPaySetupFutureUsage = "none"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsSatispayCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsSatispayCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsSatispayCaptureMethodManual CheckoutSessionPaymentMethodOptionsSatispayCaptureMethod = "manual"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsScalapayCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsScalapayCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsScalapayCaptureMethodManual CheckoutSessionPaymentMethodOptionsScalapayCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsSEPADebitSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsSEPADebitSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsSEPADebitSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsSEPADebitSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsSEPADebitSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsSEPADebitSetupFutureUsage = "off_session"
	CheckoutSessionPaymentMethodOptionsSEPADebitSetupFutureUsageOnSession  CheckoutSessionPaymentMethodOptionsSEPADebitSetupFutureUsage = "on_session"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsSequraCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsSequraCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsSequraCaptureMethodManual CheckoutSessionPaymentMethodOptionsSequraCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsSofortSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsSofortSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsSofortSetupFutureUsageNone CheckoutSessionPaymentMethodOptionsSofortSetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsStripeBalanceSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsStripeBalanceSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsStripeBalanceSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsStripeBalanceSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsStripeBalanceSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsStripeBalanceSetupFutureUsage = "off_session"
)

// Controls when the funds will be captured from the customer's account.
type CheckoutSessionPaymentMethodOptionsSunbitCaptureMethod string

// List of values that CheckoutSessionPaymentMethodOptionsSunbitCaptureMethod can take
const (
	CheckoutSessionPaymentMethodOptionsSunbitCaptureMethodManual CheckoutSessionPaymentMethodOptionsSunbitCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsSunbitSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsSunbitSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsSunbitSetupFutureUsageNone CheckoutSessionPaymentMethodOptionsSunbitSetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsTWINTSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsTWINTSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsTWINTSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsTWINTSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsTWINTSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsTWINTSetupFutureUsage = "off_session"
)

// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
type CheckoutSessionPaymentMethodOptionsUpiMandateOptionsAmountType string

// List of values that CheckoutSessionPaymentMethodOptionsUpiMandateOptionsAmountType can take
const (
	CheckoutSessionPaymentMethodOptionsUpiMandateOptionsAmountTypeFixed   CheckoutSessionPaymentMethodOptionsUpiMandateOptionsAmountType = "fixed"
	CheckoutSessionPaymentMethodOptionsUpiMandateOptionsAmountTypeMaximum CheckoutSessionPaymentMethodOptionsUpiMandateOptionsAmountType = "maximum"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsUpiSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsUpiSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsUpiSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsUpiSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsUpiSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsUpiSetupFutureUsage = "off_session"
	CheckoutSessionPaymentMethodOptionsUpiSetupFutureUsageOnSession  CheckoutSessionPaymentMethodOptionsUpiSetupFutureUsage = "on_session"
)

// The account subcategories to use to filter for possible accounts to link. Valid subcategories are `checking` and `savings`.
type CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory string

// List of values that CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory can take
const (
	CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategoryChecking CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory = "checking"
	CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategorySavings  CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory = "savings"
)

// Settings for configuring manual entry of account details.
type CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryMode string

// List of values that CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryMode can take
const (
	CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryModeAutomatic CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryMode = "automatic"
	CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryModeCustom    CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryMode = "custom"
)

// The list of permissions to request. The `payment_method` permission must be included.
type CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission string

// List of values that CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission can take
const (
	CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionBalances      CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "balances"
	CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionOwnership     CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "ownership"
	CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionPaymentMethod CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "payment_method"
	CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionTransactions  CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "transactions"
)

// Data features requested to be retrieved upon account creation.
type CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch string

// List of values that CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch can take
const (
	CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchBalances         CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "balances"
	CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchInferredBalances CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "inferred_balances"
	CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchOwnership        CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "ownership"
	CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchTransactions     CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "transactions"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsUSBankAccountSetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsUSBankAccountSetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsUSBankAccountSetupFutureUsageNone       CheckoutSessionPaymentMethodOptionsUSBankAccountSetupFutureUsage = "none"
	CheckoutSessionPaymentMethodOptionsUSBankAccountSetupFutureUsageOffSession CheckoutSessionPaymentMethodOptionsUSBankAccountSetupFutureUsage = "off_session"
	CheckoutSessionPaymentMethodOptionsUSBankAccountSetupFutureUsageOnSession  CheckoutSessionPaymentMethodOptionsUSBankAccountSetupFutureUsage = "on_session"
)

// Bank account verification method. The default value is `automatic`.
type CheckoutSessionPaymentMethodOptionsUSBankAccountVerificationMethod string

// List of values that CheckoutSessionPaymentMethodOptionsUSBankAccountVerificationMethod can take
const (
	CheckoutSessionPaymentMethodOptionsUSBankAccountVerificationMethodAutomatic CheckoutSessionPaymentMethodOptionsUSBankAccountVerificationMethod = "automatic"
	CheckoutSessionPaymentMethodOptionsUSBankAccountVerificationMethodInstant   CheckoutSessionPaymentMethodOptionsUSBankAccountVerificationMethod = "instant"
)

// The client type that the end customer will pay from
type CheckoutSessionPaymentMethodOptionsWeChatPayClient string

// List of values that CheckoutSessionPaymentMethodOptionsWeChatPayClient can take
const (
	CheckoutSessionPaymentMethodOptionsWeChatPayClientAndroid CheckoutSessionPaymentMethodOptionsWeChatPayClient = "android"
	CheckoutSessionPaymentMethodOptionsWeChatPayClientIOS     CheckoutSessionPaymentMethodOptionsWeChatPayClient = "ios"
	CheckoutSessionPaymentMethodOptionsWeChatPayClientWeb     CheckoutSessionPaymentMethodOptionsWeChatPayClient = "web"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type CheckoutSessionPaymentMethodOptionsWeChatPaySetupFutureUsage string

// List of values that CheckoutSessionPaymentMethodOptionsWeChatPaySetupFutureUsage can take
const (
	CheckoutSessionPaymentMethodOptionsWeChatPaySetupFutureUsageNone CheckoutSessionPaymentMethodOptionsWeChatPaySetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with the payment method collected by this Checkout Session.
type CheckoutSessionPaymentSettingsSetupFutureUsage string

// List of values that CheckoutSessionPaymentSettingsSetupFutureUsage can take
const (
	CheckoutSessionPaymentSettingsSetupFutureUsageOffSession CheckoutSessionPaymentSettingsSetupFutureUsage = "off_session"
	CheckoutSessionPaymentSettingsSetupFutureUsageOnSession  CheckoutSessionPaymentSettingsSetupFutureUsage = "on_session"
)

// The payment status of the Checkout Session, one of `paid`, `unpaid`, or `no_payment_required`.
// You can use this value to decide when to fulfill your customer's order.
type CheckoutSessionPaymentStatus string

// List of values that CheckoutSessionPaymentStatus can take
const (
	CheckoutSessionPaymentStatusNoPaymentRequired CheckoutSessionPaymentStatus = "no_payment_required"
	CheckoutSessionPaymentStatusPaid              CheckoutSessionPaymentStatus = "paid"
	CheckoutSessionPaymentStatusUnpaid            CheckoutSessionPaymentStatus = "unpaid"
)

// Determines which entity is allowed to update the line items.
//
// Default is `client_only`. Stripe Checkout client will automatically update the line items. If set to `server_only`, only your server is allowed to update the line items.
//
// When set to `server_only`, you must add the onLineItemsChange event handler when initializing the Stripe Checkout client and manually update the line items from your server using the Stripe API.
type CheckoutSessionPermissionsUpdateLineItems string

// List of values that CheckoutSessionPermissionsUpdateLineItems can take
const (
	CheckoutSessionPermissionsUpdateLineItemsClientOnly CheckoutSessionPermissionsUpdateLineItems = "client_only"
	CheckoutSessionPermissionsUpdateLineItemsServerOnly CheckoutSessionPermissionsUpdateLineItems = "server_only"
)

// Determines which entity is allowed to update the shipping details.
//
// Default is `client_only`. Stripe Checkout client will automatically update the shipping details. If set to `server_only`, only your server is allowed to update the shipping details.
//
// This parameter is only supported when `ui_mode=elements`.
type CheckoutSessionPermissionsUpdateShippingDetails string

// List of values that CheckoutSessionPermissionsUpdateShippingDetails can take
const (
	CheckoutSessionPermissionsUpdateShippingDetailsClientOnly CheckoutSessionPermissionsUpdateShippingDetails = "client_only"
	CheckoutSessionPermissionsUpdateShippingDetailsServerOnly CheckoutSessionPermissionsUpdateShippingDetails = "server_only"
)

// Indicates whether this object and its related objects have been redacted or not.
type CheckoutSessionRedactionStatus string

// List of values that CheckoutSessionRedactionStatus can take
const (
	CheckoutSessionRedactionStatusProcessing CheckoutSessionRedactionStatus = "processing"
	CheckoutSessionRedactionStatusRedacted   CheckoutSessionRedactionStatus = "redacted"
	CheckoutSessionRedactionStatusValidated  CheckoutSessionRedactionStatus = "validated"
)

// This parameter applies to `ui_mode: embedded_page`. Learn more about the [redirect behavior](https://docs.stripe.com/payments/checkout/custom-success-page?payment-ui=embedded-form) of embedded sessions. Defaults to `always`.
type CheckoutSessionRedirectOnCompletion string

// List of values that CheckoutSessionRedirectOnCompletion can take
const (
	CheckoutSessionRedirectOnCompletionAlways     CheckoutSessionRedirectOnCompletion = "always"
	CheckoutSessionRedirectOnCompletionIfRequired CheckoutSessionRedirectOnCompletion = "if_required"
	CheckoutSessionRedirectOnCompletionNever      CheckoutSessionRedirectOnCompletion = "never"
)

// Uses the `allow_redisplay` value of each saved payment method to filter the set presented to a returning customer. By default, only saved payment methods with 'allow_redisplay: ‘always' are shown in Checkout.
type CheckoutSessionSavedPaymentMethodOptionsAllowRedisplayFilter string

// List of values that CheckoutSessionSavedPaymentMethodOptionsAllowRedisplayFilter can take
const (
	CheckoutSessionSavedPaymentMethodOptionsAllowRedisplayFilterAlways      CheckoutSessionSavedPaymentMethodOptionsAllowRedisplayFilter = "always"
	CheckoutSessionSavedPaymentMethodOptionsAllowRedisplayFilterLimited     CheckoutSessionSavedPaymentMethodOptionsAllowRedisplayFilter = "limited"
	CheckoutSessionSavedPaymentMethodOptionsAllowRedisplayFilterUnspecified CheckoutSessionSavedPaymentMethodOptionsAllowRedisplayFilter = "unspecified"
)

// Enable customers to choose if they wish to remove their saved payment methods. Disabled by default.
type CheckoutSessionSavedPaymentMethodOptionsPaymentMethodRemove string

// List of values that CheckoutSessionSavedPaymentMethodOptionsPaymentMethodRemove can take
const (
	CheckoutSessionSavedPaymentMethodOptionsPaymentMethodRemoveDisabled CheckoutSessionSavedPaymentMethodOptionsPaymentMethodRemove = "disabled"
	CheckoutSessionSavedPaymentMethodOptionsPaymentMethodRemoveEnabled  CheckoutSessionSavedPaymentMethodOptionsPaymentMethodRemove = "enabled"
)

// Enable customers to choose if they wish to save their payment method for future use. Disabled by default.
type CheckoutSessionSavedPaymentMethodOptionsPaymentMethodSave string

// List of values that CheckoutSessionSavedPaymentMethodOptionsPaymentMethodSave can take
const (
	CheckoutSessionSavedPaymentMethodOptionsPaymentMethodSaveDisabled CheckoutSessionSavedPaymentMethodOptionsPaymentMethodSave = "disabled"
	CheckoutSessionSavedPaymentMethodOptionsPaymentMethodSaveEnabled  CheckoutSessionSavedPaymentMethodOptionsPaymentMethodSave = "enabled"
)

// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
type CheckoutSessionShippingCostTaxTaxabilityReason string

// List of values that CheckoutSessionShippingCostTaxTaxabilityReason can take
const (
	CheckoutSessionShippingCostTaxTaxabilityReasonCustomerExempt       CheckoutSessionShippingCostTaxTaxabilityReason = "customer_exempt"
	CheckoutSessionShippingCostTaxTaxabilityReasonNotCollecting        CheckoutSessionShippingCostTaxTaxabilityReason = "not_collecting"
	CheckoutSessionShippingCostTaxTaxabilityReasonNotSubjectToTax      CheckoutSessionShippingCostTaxTaxabilityReason = "not_subject_to_tax"
	CheckoutSessionShippingCostTaxTaxabilityReasonNotSupported         CheckoutSessionShippingCostTaxTaxabilityReason = "not_supported"
	CheckoutSessionShippingCostTaxTaxabilityReasonPortionProductExempt CheckoutSessionShippingCostTaxTaxabilityReason = "portion_product_exempt"
	CheckoutSessionShippingCostTaxTaxabilityReasonPortionReducedRated  CheckoutSessionShippingCostTaxTaxabilityReason = "portion_reduced_rated"
	CheckoutSessionShippingCostTaxTaxabilityReasonPortionStandardRated CheckoutSessionShippingCostTaxTaxabilityReason = "portion_standard_rated"
	CheckoutSessionShippingCostTaxTaxabilityReasonProductExempt        CheckoutSessionShippingCostTaxTaxabilityReason = "product_exempt"
	CheckoutSessionShippingCostTaxTaxabilityReasonProductExemptHoliday CheckoutSessionShippingCostTaxTaxabilityReason = "product_exempt_holiday"
	CheckoutSessionShippingCostTaxTaxabilityReasonProportionallyRated  CheckoutSessionShippingCostTaxTaxabilityReason = "proportionally_rated"
	CheckoutSessionShippingCostTaxTaxabilityReasonReducedRated         CheckoutSessionShippingCostTaxTaxabilityReason = "reduced_rated"
	CheckoutSessionShippingCostTaxTaxabilityReasonReverseCharge        CheckoutSessionShippingCostTaxTaxabilityReason = "reverse_charge"
	CheckoutSessionShippingCostTaxTaxabilityReasonStandardRated        CheckoutSessionShippingCostTaxTaxabilityReason = "standard_rated"
	CheckoutSessionShippingCostTaxTaxabilityReasonTaxableBasisReduced  CheckoutSessionShippingCostTaxTaxabilityReason = "taxable_basis_reduced"
	CheckoutSessionShippingCostTaxTaxabilityReasonZeroRated            CheckoutSessionShippingCostTaxTaxabilityReason = "zero_rated"
)

// The status of the Checkout Session, one of `open`, `complete`, or `expired`.
type CheckoutSessionStatus string

// List of values that CheckoutSessionStatus can take
const (
	CheckoutSessionStatusComplete CheckoutSessionStatus = "complete"
	CheckoutSessionStatusExpired  CheckoutSessionStatus = "expired"
	CheckoutSessionStatusOpen     CheckoutSessionStatus = "open"
)

// Describes the type of transaction being performed by Checkout in order to customize
// relevant text on the page, such as the submit button. `submit_type` can only be
// specified on Checkout Sessions in `payment` or `subscription` mode. If blank or `auto`,
// `pay` is used for `payment` mode sessions and `subscribe` for `subscription` mode sessions.
type CheckoutSessionSubmitType string

// List of values that CheckoutSessionSubmitType can take
const (
	CheckoutSessionSubmitTypeAuto      CheckoutSessionSubmitType = "auto"
	CheckoutSessionSubmitTypeBook      CheckoutSessionSubmitType = "book"
	CheckoutSessionSubmitTypeDonate    CheckoutSessionSubmitType = "donate"
	CheckoutSessionSubmitTypePay       CheckoutSessionSubmitType = "pay"
	CheckoutSessionSubmitTypeSubscribe CheckoutSessionSubmitType = "subscribe"
)

// Indicates whether a tax ID is required on the payment page
type CheckoutSessionTaxIDCollectionRequired string

// List of values that CheckoutSessionTaxIDCollectionRequired can take
const (
	CheckoutSessionTaxIDCollectionRequiredIfSupported CheckoutSessionTaxIDCollectionRequired = "if_supported"
	CheckoutSessionTaxIDCollectionRequiredNever       CheckoutSessionTaxIDCollectionRequired = "never"
)

// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
type CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason string

// List of values that CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason can take
const (
	CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonCustomerExempt       CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason = "customer_exempt"
	CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonNotCollecting        CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason = "not_collecting"
	CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonNotSubjectToTax      CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason = "not_subject_to_tax"
	CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonNotSupported         CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason = "not_supported"
	CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonPortionProductExempt CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason = "portion_product_exempt"
	CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonPortionReducedRated  CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason = "portion_reduced_rated"
	CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonPortionStandardRated CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason = "portion_standard_rated"
	CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonProductExempt        CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason = "product_exempt"
	CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonProductExemptHoliday CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason = "product_exempt_holiday"
	CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonProportionallyRated  CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason = "proportionally_rated"
	CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonReducedRated         CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason = "reduced_rated"
	CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonReverseCharge        CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason = "reverse_charge"
	CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonStandardRated        CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason = "standard_rated"
	CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonTaxableBasisReduced  CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason = "taxable_basis_reduced"
	CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonZeroRated            CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason = "zero_rated"
)

// The UI mode of the Session. Defaults to `hosted_page`.
type CheckoutSessionUIMode string

// List of values that CheckoutSessionUIMode can take
const (
	CheckoutSessionUIModeElements     CheckoutSessionUIMode = "elements"
	CheckoutSessionUIModeEmbeddedPage CheckoutSessionUIMode = "embedded_page"
	CheckoutSessionUIModeForm         CheckoutSessionUIMode = "form"
	CheckoutSessionUIModeHostedPage   CheckoutSessionUIMode = "hosted_page"
)

// Describes whether Checkout should display Link. Defaults to `auto`.
type CheckoutSessionWalletOptionsLinkDisplay string

// List of values that CheckoutSessionWalletOptionsLinkDisplay can take
const (
	CheckoutSessionWalletOptionsLinkDisplayAuto  CheckoutSessionWalletOptionsLinkDisplay = "auto"
	CheckoutSessionWalletOptionsLinkDisplayNever CheckoutSessionWalletOptionsLinkDisplay = "never"
)

type CheckoutSessionCheckoutItemType string

// List of values that CheckoutSessionCheckoutItemType can take
const (
	CheckoutSessionCheckoutItemTypeRateCardSubscriptionItem    CheckoutSessionCheckoutItemType = "rate_card_subscription_item"
	CheckoutSessionCheckoutItemTypePricingPlanSubscriptionItem CheckoutSessionCheckoutItemType = "pricing_plan_subscription_item"
)

type CheckoutSessionCheckoutItemPricingPlanSubscriptionItemComponentConfigurationsType string

// List of values that CheckoutSessionCheckoutItemPricingPlanSubscriptionItemComponentConfigurationsType can take
const (
	CheckoutSessionCheckoutItemPricingPlanSubscriptionItemComponentConfigurationsTypeLicenseFeeComponent CheckoutSessionCheckoutItemPricingPlanSubscriptionItemComponentConfigurationsType = "license_fee_component"
)

// Only return the Checkout Sessions for the Customer details specified.
type CheckoutSessionListCustomerDetailsParams struct {
	// Customer's email address.
	Email *string `form:"email" json:"email"`
}

// Returns a list of Checkout Sessions.
type CheckoutSessionListParams struct {
	ListParams `form:"*"`
	// Only return Checkout Sessions that were created during the given date interval.
	Created *int64 `form:"created" json:"created,omitempty"`
	// Only return Checkout Sessions that were created during the given date interval.
	CreatedRange *RangeQueryParams `form:"created" json:"-"`
	// Only return the Checkout Sessions for the Customer specified.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// Only return the Checkout Sessions for the Account specified.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// Only return the Checkout Sessions for the Customer details specified.
	CustomerDetails *CheckoutSessionListCustomerDetailsParams `form:"customer_details" json:"customer_details,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Only return the Checkout Session for the PaymentIntent specified.
	PaymentIntent *string `form:"payment_intent" json:"payment_intent,omitempty"`
	// Only return the Checkout Sessions for the Payment Link specified.
	PaymentLink *string `form:"payment_link" json:"payment_link,omitempty"`
	// Only return the Checkout Sessions matching the given status.
	Status *string `form:"status" json:"status,omitempty"`
	// Only return the Checkout Session for the subscription specified.
	Subscription *string `form:"subscription" json:"subscription,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CheckoutSessionListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Settings for price localization with [Adaptive Pricing](https://docs.stripe.com/payments/checkout/adaptive-pricing).
type CheckoutSessionAdaptivePricingParams struct {
	// If set to `true`, Adaptive Pricing is available on [eligible sessions](https://docs.stripe.com/payments/currencies/localize-prices/adaptive-pricing?payment-ui=stripe-hosted#restrictions). Defaults to your [dashboard setting](https://dashboard.stripe.com/settings/adaptive-pricing).
	Enabled *bool `form:"enabled" json:"enabled,omitempty"`
}

// Configure a Checkout Session that can be used to recover an expired session.
type CheckoutSessionAfterExpirationRecoveryParams struct {
	// Enables user redeemable promotion codes on the recovered Checkout Sessions. Defaults to `false`
	AllowPromotionCodes *bool `form:"allow_promotion_codes" json:"allow_promotion_codes,omitempty"`
	// If `true`, a recovery URL will be generated to recover this Checkout Session if it
	// expires before a successful transaction is completed. It will be attached to the
	// Checkout Session object upon expiration.
	Enabled *bool `form:"enabled" json:"enabled"`
}

// Configure actions after a Checkout Session has expired. You can't set this parameter if `ui_mode` is `elements` or `form`.
type CheckoutSessionAfterExpirationParams struct {
	// Configure a Checkout Session that can be used to recover an expired session.
	Recovery *CheckoutSessionAfterExpirationRecoveryParams `form:"recovery" json:"recovery,omitempty"`
}

// Settings for calculating and adding a pass-through fee (a convenience or service fee) to this session.
type CheckoutSessionAutomaticPassThroughFeeParams struct {
	// Whether the fee is calculated on the amount due before or after tax. Required when `enabled` is `true`.
	CalculationBasis *string `form:"calculation_basis" json:"calculation_basis,omitempty"`
	// Set to `true` to calculate a pass-through fee using the customer's payment method details and location.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The type of fee to calculate. Required when `enabled` is `true`.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for automatic surcharge calculation for this session.
type CheckoutSessionAutomaticSurchargeParams struct {
	// Determines which amount serves as the basis for calculating the surcharge.
	CalculationBasis *string `form:"calculation_basis" json:"calculation_basis,omitempty"`
	// Set to `true` to calculate surcharge automatically using the customer's card details and location.
	Enabled *bool `form:"enabled" json:"enabled"`
	// Specifies whether the surcharge is considered inclusive or exclusive of taxes.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type CheckoutSessionAutomaticTaxLiabilityParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Settings for automatic tax lookup for this session and resulting payments, invoices, and subscriptions.
type CheckoutSessionAutomaticTaxParams struct {
	// Controls how much address information Checkout collects when [automatic_tax](https://stripe.com/docs/api/checkout/sessions/object#checkout_session_object-automatic_tax-enabled) is enabled.
	//
	// Defaults to `full`, which collects the address fields needed for the most accurate tax calculation. Set to `minimal` to collect only the fields required for tax in the buyer's country, accepting potentially less precise tax calculation in exchange for a streamlined form.
	//
	// Only honored when `automatic_tax.enabled` is `true`, `billing_address_collection` is `auto`, the resolved tax address source is the session billing address, and `ui_mode` is `form`.
	AddressCollectionPrecision *string `form:"address_collection_precision" json:"address_collection_precision,omitempty"`
	// Set to `true` to [calculate tax automatically](https://docs.stripe.com/tax) using the customer's location.
	//
	// Enabling this parameter causes Checkout to collect any billing address information necessary for tax calculation.
	Enabled *bool `form:"enabled" json:"enabled,omitempty"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *CheckoutSessionAutomaticTaxLiabilityParams `form:"liability" json:"liability,omitempty"`
}

// The icon for the Checkout Session. For best results, use a square image.
type CheckoutSessionBrandingSettingsIconParams struct {
	// The ID of a [File upload](https://stripe.com/docs/api/files) representing the icon. Purpose must be `business_icon`. Required if `type` is `file` and disallowed otherwise.
	File *string `form:"file" json:"file,omitempty"`
	// The type of image for the icon. Must be one of `file` or `url`.
	Type *string `form:"type" json:"type"`
	// The URL of the image. Required if `type` is `url` and disallowed otherwise.
	URL *string `form:"url" json:"url,omitempty"`
}

// The logo for the Checkout Session.
type CheckoutSessionBrandingSettingsLogoParams struct {
	// The ID of a [File upload](https://stripe.com/docs/api/files) representing the logo. Purpose must be `business_logo`. Required if `type` is `file` and disallowed otherwise.
	File *string `form:"file" json:"file,omitempty"`
	// The type of image for the logo. Must be one of `file` or `url`.
	Type *string `form:"type" json:"type"`
	// The URL of the image. Required if `type` is `url` and disallowed otherwise.
	URL *string `form:"url" json:"url,omitempty"`
}

// The branding settings for the Checkout Session. This parameter is not allowed if ui_mode is `elements`.
type CheckoutSessionBrandingSettingsParams struct {
	// A hex color value starting with `#` representing the background color for the Checkout Session.
	BackgroundColor *string `form:"background_color" json:"background_color,omitempty"`
	// The border style for the Checkout Session.
	BorderStyle *string `form:"border_style" json:"border_style,omitempty"`
	// A hex color value starting with `#` representing the button color for the Checkout Session.
	ButtonColor *string `form:"button_color" json:"button_color,omitempty"`
	// A string to override the business name shown on the Checkout Session. This only shows at the top of the Checkout page, and your business name still appears in terms, receipts, and other places.
	DisplayName *string `form:"display_name" json:"display_name,omitempty"`
	// The font family for the Checkout Session corresponding to one of the [supported font families](https://docs.stripe.com/payments/checkout/customization/appearance?payment-ui=stripe-hosted#font-compatibility).
	FontFamily *string `form:"font_family" json:"font_family,omitempty"`
	// The icon for the Checkout Session. For best results, use a square image.
	Icon *CheckoutSessionBrandingSettingsIconParams `form:"icon" json:"icon,omitempty"`
	// The logo for the Checkout Session.
	Logo        *CheckoutSessionBrandingSettingsLogoParams        `form:"logo" json:"logo,omitempty"`
	UnsetFields []CheckoutSessionBrandingSettingsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionBrandingSettingsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionBrandingSettingsParams.
type CheckoutSessionBrandingSettingsParamsUnsetField string

const (
	CheckoutSessionBrandingSettingsParamsUnsetFieldBackgroundColor CheckoutSessionBrandingSettingsParamsUnsetField = "background_color"
	CheckoutSessionBrandingSettingsParamsUnsetFieldBorderStyle     CheckoutSessionBrandingSettingsParamsUnsetField = "border_style"
	CheckoutSessionBrandingSettingsParamsUnsetFieldButtonColor     CheckoutSessionBrandingSettingsParamsUnsetField = "button_color"
	CheckoutSessionBrandingSettingsParamsUnsetFieldFontFamily      CheckoutSessionBrandingSettingsParamsUnsetField = "font_family"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionBrandingSettingsParams) AddUnsetField(field CheckoutSessionBrandingSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Determines the display of payment method reuse agreement text in the UI. If set to `hidden`, it will hide legal text related to the reuse of a payment method.
type CheckoutSessionConsentCollectionPaymentMethodReuseAgreementParams struct {
	// Determines the position and visibility of the payment method reuse agreement in the UI. When set to `auto`, Stripe's
	// defaults will be used. When set to `hidden`, the payment method reuse agreement text will always be hidden in the UI.
	Position *string `form:"position" json:"position"`
}

// Configure fields for the Checkout Session to gather active consent from customers.
type CheckoutSessionConsentCollectionParams struct {
	// Determines the display of payment method reuse agreement text in the UI. If set to `hidden`, it will hide legal text related to the reuse of a payment method.
	PaymentMethodReuseAgreement *CheckoutSessionConsentCollectionPaymentMethodReuseAgreementParams `form:"payment_method_reuse_agreement" json:"payment_method_reuse_agreement,omitempty"`
	// If set to `auto`, enables the collection of customer consent for promotional communications. The Checkout
	// Session will determine whether to display an option to opt into promotional communication
	// from the merchant depending on the customer's locale. Only available to US merchants and US customers.
	Promotions *string `form:"promotions" json:"promotions,omitempty"`
	// If set to `required`, it requires customers to check a terms of service checkbox before being able to pay.
	// There must be a valid terms of service URL set in your [Dashboard settings](https://dashboard.stripe.com/settings/public).
	TermsOfService *string `form:"terms_of_service" json:"terms_of_service,omitempty"`
}

// The options available for the customer to select. Up to 200 options allowed.
type CheckoutSessionCustomFieldDropdownOptionParams struct {
	// The label for the option, displayed to the customer. Up to 100 characters.
	Label *string `form:"label" json:"label"`
	// The value for this option, not displayed to the customer, used by your integration to reconcile the option selected by the customer. Must be unique to this option, alphanumeric, and up to 100 characters.
	Value *string `form:"value" json:"value"`
}

// Configuration for `type=dropdown` fields.
type CheckoutSessionCustomFieldDropdownParams struct {
	// The value that pre-fills the field on the payment page. Must match a `value` in the `options` array.
	DefaultValue *string `form:"default_value" json:"default_value,omitempty"`
	// The options available for the customer to select. Up to 200 options allowed.
	Options []*CheckoutSessionCustomFieldDropdownOptionParams `form:"options" json:"options"`
}

// The label for the field, displayed to the customer.
type CheckoutSessionCustomFieldLabelParams struct {
	// Custom text for the label, displayed to the customer. Up to 100 characters.
	Custom *string `form:"custom" json:"custom"`
	// The type of the label.
	Type *string `form:"type" json:"type"`
}

// Configuration for `type=numeric` fields.
type CheckoutSessionCustomFieldNumericParams struct {
	// The value that pre-fills the field on the payment page.
	DefaultValue *string `form:"default_value" json:"default_value,omitempty"`
	// The maximum character length constraint for the customer's input.
	MaximumLength *int64 `form:"maximum_length" json:"maximum_length,omitempty"`
	// The minimum character length requirement for the customer's input.
	MinimumLength *int64 `form:"minimum_length" json:"minimum_length,omitempty"`
}

// Configuration for `type=text` fields.
type CheckoutSessionCustomFieldTextParams struct {
	// The value that pre-fills the field on the payment page.
	DefaultValue *string `form:"default_value" json:"default_value,omitempty"`
	// The maximum character length constraint for the customer's input.
	MaximumLength *int64 `form:"maximum_length" json:"maximum_length,omitempty"`
	// The minimum character length requirement for the customer's input.
	MinimumLength *int64 `form:"minimum_length" json:"minimum_length,omitempty"`
}

// Collect additional information from your customer using custom fields. Up to 3 fields are supported. You can't set this parameter if `ui_mode` is `elements`.
type CheckoutSessionCustomFieldParams struct {
	// Configuration for `type=dropdown` fields.
	Dropdown *CheckoutSessionCustomFieldDropdownParams `form:"dropdown" json:"dropdown,omitempty"`
	// String of your choice that your integration can use to reconcile this field. Must be unique to this field, contain only ASCII letters, digits, underscores, or hyphens, and be up to 200 characters.
	Key *string `form:"key" json:"key"`
	// The label for the field, displayed to the customer.
	Label *CheckoutSessionCustomFieldLabelParams `form:"label" json:"label"`
	// Configuration for `type=numeric` fields.
	Numeric *CheckoutSessionCustomFieldNumericParams `form:"numeric" json:"numeric,omitempty"`
	// Whether the customer is required to complete the field before completing the Checkout Session. Defaults to `false`.
	Optional *bool `form:"optional" json:"optional,omitempty"`
	// Configuration for `type=text` fields.
	Text *CheckoutSessionCustomFieldTextParams `form:"text" json:"text,omitempty"`
	// The type of the field.
	Type *string `form:"type" json:"type"`
}

// Options keyed by custom payment method type IDs (e.g., `cpmt_123`). Each ID must belong to your account and be included in `custom_payment_method_types`. Only available in `payment` mode.
type CheckoutSessionCustomPaymentMethodOptionsParams struct {
	// Use `off_session` to set up this custom payment method for future payments when the customer is absent. Use `none` to disable setup for future usage.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Custom text that should be displayed after the payment confirmation button.
type CheckoutSessionCustomTextAfterSubmitParams struct {
	// Text can be up to 1200 characters in length.
	Message *string `form:"message" json:"message"`
}

// Custom text that should be displayed alongside shipping address collection.
type CheckoutSessionCustomTextShippingAddressParams struct {
	// Text can be up to 1200 characters in length.
	Message *string `form:"message" json:"message"`
}

// Custom text that should be displayed alongside the payment confirmation button.
type CheckoutSessionCustomTextSubmitParams struct {
	// Text can be up to 1200 characters in length.
	Message *string `form:"message" json:"message"`
}

// Custom text that should be displayed in place of the default terms of service agreement text.
type CheckoutSessionCustomTextTermsOfServiceAcceptanceParams struct {
	// Text can be up to 1200 characters in length.
	Message *string `form:"message" json:"message"`
}

// Display additional text for your customers using custom text. You can't set this parameter if `ui_mode` is `elements`.
type CheckoutSessionCustomTextParams struct {
	// Custom text that should be displayed after the payment confirmation button.
	AfterSubmit *CheckoutSessionCustomTextAfterSubmitParams `form:"after_submit" json:"after_submit,omitempty"`
	// Custom text that should be displayed alongside shipping address collection.
	ShippingAddress *CheckoutSessionCustomTextShippingAddressParams `form:"shipping_address" json:"shipping_address,omitempty"`
	// Custom text that should be displayed alongside the payment confirmation button.
	Submit *CheckoutSessionCustomTextSubmitParams `form:"submit" json:"submit,omitempty"`
	// Custom text that should be displayed in place of the default terms of service agreement text.
	TermsOfServiceAcceptance *CheckoutSessionCustomTextTermsOfServiceAcceptanceParams `form:"terms_of_service_acceptance" json:"terms_of_service_acceptance,omitempty"`
	UnsetFields              []CheckoutSessionCustomTextParamsUnsetField              `form:"-" json:"-"`
}

// CheckoutSessionCustomTextParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCustomTextParams.
type CheckoutSessionCustomTextParamsUnsetField string

const (
	CheckoutSessionCustomTextParamsUnsetFieldAfterSubmit              CheckoutSessionCustomTextParamsUnsetField = "after_submit"
	CheckoutSessionCustomTextParamsUnsetFieldShippingAddress          CheckoutSessionCustomTextParamsUnsetField = "shipping_address"
	CheckoutSessionCustomTextParamsUnsetFieldSubmit                   CheckoutSessionCustomTextParamsUnsetField = "submit"
	CheckoutSessionCustomTextParamsUnsetFieldTermsOfServiceAcceptance CheckoutSessionCustomTextParamsUnsetField = "terms_of_service_acceptance"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCustomTextParams) AddUnsetField(field CheckoutSessionCustomTextParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Controls what fields on Customer can be updated by the Checkout Session. Can only be provided when `customer` is provided.
type CheckoutSessionCustomerUpdateParams struct {
	// Describes whether Checkout saves the billing address onto `customer.address`.
	// To always collect a full billing address, use `billing_address_collection`. Defaults to `never`.
	Address *string `form:"address" json:"address,omitempty"`
	// Describes whether Checkout saves the name onto `customer.name`. Defaults to `never`.
	Name *string `form:"name" json:"name,omitempty"`
	// Describes whether Checkout saves shipping information onto `customer.shipping`.
	// To collect shipping information, use `shipping_address_collection`. Defaults to `never`.
	Shipping *string `form:"shipping" json:"shipping,omitempty"`
}

// Data used to generate a new [Coupon](https://docs.stripe.com/api/coupon) object inline. One of `coupon` or `coupon_data` is required when updating discounts.
type CheckoutSessionDiscountCouponDataParams struct {
	// A positive integer representing the amount to subtract from an invoice total (required if `percent_off` is not passed).
	AmountOff *int64 `form:"amount_off" json:"amount_off,omitempty"`
	// Three-letter [ISO code for the currency](https://stripe.com/docs/currencies) of the `amount_off` parameter (required if `amount_off` is passed).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Specifies how long the discount will be in effect if used on a subscription. Defaults to `once`.
	Duration *string `form:"duration" json:"duration,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Name of the coupon displayed to customers on, for instance invoices, or receipts. By default the `id` is shown if `name` is not set.
	Name *string `form:"name" json:"name,omitempty"`
	// A positive float larger than 0, and smaller or equal to 100, that represents the discount the coupon will apply (required if `amount_off` is not passed).
	PercentOff  *float64                                            `form:"percent_off" json:"percent_off,omitempty"`
	UnsetFields []CheckoutSessionDiscountCouponDataParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionDiscountCouponDataParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionDiscountCouponDataParams.
type CheckoutSessionDiscountCouponDataParamsUnsetField string

const (
	CheckoutSessionDiscountCouponDataParamsUnsetFieldMetadata CheckoutSessionDiscountCouponDataParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionDiscountCouponDataParams) AddUnsetField(field CheckoutSessionDiscountCouponDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionDiscountCouponDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The coupon or promotion code to apply to this Session. Currently, only up to one may be specified.
type CheckoutSessionDiscountParams struct {
	// The ID of the [Coupon](https://docs.stripe.com/api/coupons) to apply to this Session. One of `coupon` or `coupon_data` is required when updating discounts.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// Data used to generate a new [Coupon](https://docs.stripe.com/api/coupon) object inline. One of `coupon` or `coupon_data` is required when updating discounts.
	CouponData *CheckoutSessionDiscountCouponDataParams `form:"coupon_data" json:"coupon_data,omitempty"`
	// The ID of a promotion code to apply to this Session.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// Default custom fields to be displayed on invoices for this customer.
type CheckoutSessionInvoiceCreationInvoiceDataCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type CheckoutSessionInvoiceCreationInvoiceDataIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Default options for invoice PDF rendering for this customer.
type CheckoutSessionInvoiceCreationInvoiceDataRenderingOptionsParams struct {
	// How line-item prices and amounts will be displayed with respect to tax on invoice PDFs. One of `exclude_tax` or `include_inclusive_tax`. `include_inclusive_tax` will include inclusive tax (and exclude exclusive tax) in invoice PDF amounts. `exclude_tax` will exclude all tax (inclusive and exclusive alike) from invoice PDF amounts.
	AmountTaxDisplay *string `form:"amount_tax_display" json:"amount_tax_display,omitempty"`
	// ID of the invoice rendering template to use for this invoice.
	Template *string `form:"template" json:"template,omitempty"`
	// The specific version of the invoice rendering template to use for this invoice. If not specified, the latest version of the template will be used. Only available in unified mode.
	TemplateVersion *int64                                                                      `form:"template_version" json:"template_version,omitempty"`
	UnsetFields     []CheckoutSessionInvoiceCreationInvoiceDataRenderingOptionsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionInvoiceCreationInvoiceDataRenderingOptionsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionInvoiceCreationInvoiceDataRenderingOptionsParams.
type CheckoutSessionInvoiceCreationInvoiceDataRenderingOptionsParamsUnsetField string

const (
	CheckoutSessionInvoiceCreationInvoiceDataRenderingOptionsParamsUnsetFieldAmountTaxDisplay CheckoutSessionInvoiceCreationInvoiceDataRenderingOptionsParamsUnsetField = "amount_tax_display"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionInvoiceCreationInvoiceDataRenderingOptionsParams) AddUnsetField(field CheckoutSessionInvoiceCreationInvoiceDataRenderingOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Parameters passed when creating invoices for payment-mode Checkout Sessions.
type CheckoutSessionInvoiceCreationInvoiceDataParams struct {
	// The account tax IDs associated with the invoice.
	AccountTaxIDs []*string `form:"account_tax_ids" json:"account_tax_ids,omitempty"`
	// Default custom fields to be displayed on invoices for this customer.
	CustomFields []*CheckoutSessionInvoiceCreationInvoiceDataCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Default footer to be displayed on invoices for this customer.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer *CheckoutSessionInvoiceCreationInvoiceDataIssuerParams `form:"issuer" json:"issuer,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Default options for invoice PDF rendering for this customer.
	RenderingOptions *CheckoutSessionInvoiceCreationInvoiceDataRenderingOptionsParams `form:"rendering_options" json:"rendering_options,omitempty"`
	UnsetFields      []CheckoutSessionInvoiceCreationInvoiceDataParamsUnsetField      `form:"-" json:"-"`
}

// CheckoutSessionInvoiceCreationInvoiceDataParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionInvoiceCreationInvoiceDataParams.
type CheckoutSessionInvoiceCreationInvoiceDataParamsUnsetField string

const (
	CheckoutSessionInvoiceCreationInvoiceDataParamsUnsetFieldAccountTaxIDs    CheckoutSessionInvoiceCreationInvoiceDataParamsUnsetField = "account_tax_ids"
	CheckoutSessionInvoiceCreationInvoiceDataParamsUnsetFieldCustomFields     CheckoutSessionInvoiceCreationInvoiceDataParamsUnsetField = "custom_fields"
	CheckoutSessionInvoiceCreationInvoiceDataParamsUnsetFieldRenderingOptions CheckoutSessionInvoiceCreationInvoiceDataParamsUnsetField = "rendering_options"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionInvoiceCreationInvoiceDataParams) AddUnsetField(field CheckoutSessionInvoiceCreationInvoiceDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionInvoiceCreationInvoiceDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Generate a post-purchase Invoice for one-time payments.
//
// You can't use `invoice_creation` with manual capture. If you set `payment_intent_data.capture_method` to `manual`, omit `invoice_creation`.
// For supported payment methods, [capture the Session's PaymentIntent](https://docs.stripe.com/api/payment_intents/capture) when its status is `requires_capture` and before the authorization expires.
type CheckoutSessionInvoiceCreationParams struct {
	// Set to `true` to enable invoice creation.
	Enabled *bool `form:"enabled" json:"enabled,omitempty"`
	// Parameters passed when creating invoices for payment-mode Checkout Sessions.
	InvoiceData *CheckoutSessionInvoiceCreationInvoiceDataParams `form:"invoice_data" json:"invoice_data,omitempty"`
}

// When and how many credits become available.
type CheckoutSessionItemMetronomeCommitCommitAccessScheduleScheduleItemParams struct {
	// The access amount in credit_type_id units.
	Amount *decimal.Decimal `form:"amount" json:"amount"`
	// Hour-aligned RFC 3339 timestamp in UTC at which access to the balance amount ends (exclusive).
	EndingBefore *string `form:"ending_before" json:"ending_before"`
	// Hour-aligned RFC 3339 timestamp in UTC at which access to the balance amount starts (inclusive).
	StartingAt *string `form:"starting_at" json:"starting_at"`
}

// Sets the balance amount and release schedule. Mutually exclusive with `commit_options`.
type CheckoutSessionItemMetronomeCommitCommitAccessScheduleParams struct {
	// The fixed price the buyer pays, in minor currency units.
	PriceAmount *int64 `form:"price_amount" json:"price_amount"`
	// When and how many credits become available.
	ScheduleItems []*CheckoutSessionItemMetronomeCommitCommitAccessScheduleScheduleItemParams `form:"schedule_items" json:"schedule_items"`
}

// Optionally let the buyer enter a custom access amount.
type CheckoutSessionItemMetronomeCommitCommitCommitOptionsCustomAmountParams struct {
	// Must be `true` when `custom_amount` is present. Omit `custom_amount` to disable custom amounts.
	Enabled *bool `form:"enabled" json:"enabled"`
	// Maximum `access_amount` the customer can enter. Defaults to `999999999999999` when omitted.
	Maximum *int64 `form:"maximum" json:"maximum,omitempty"`
	// Minimum `access_amount` the customer can enter. Defaults to `1` when omitted.
	Minimum *int64 `form:"minimum" json:"minimum,omitempty"`
}

// Volume-based discount tiers.
type CheckoutSessionItemMetronomeCommitCommitCommitOptionsDiscountTierParams struct {
	// Percentage discount applied to the full access_amount when it falls in this tier.
	DiscountPercentage *int64 `form:"discount_percentage" json:"discount_percentage"`
	// Upper bound (inclusive) in credit_type_id units. Use `inf` to define an unbounded tier.
	UpTo    *int64 `form:"up_to" json:"up_to"`
	UpToInf *bool  `form:"-"` // See custom AppendTo
}

// AppendTo implements custom encoding logic for CheckoutSessionItemMetronomeCommitCommitCommitOptionsDiscountTierParams.
func (p *CheckoutSessionItemMetronomeCommitCommitCommitOptionsDiscountTierParams) AppendTo(body *form.Values, keyParts []string) {
	if BoolValue(p.UpToInf) {
		body.Add(form.FormatKey(append(keyParts, "up_to")), "inf")
	}
}

// Access-amount presets for the buyer to choose from.
type CheckoutSessionItemMetronomeCommitCommitCommitOptionsOptionParams struct {
	// The access amount for this option, in credit_type_id units.
	AccessAmount *int64 `form:"access_amount" json:"access_amount"`
	// Whether this option is pre-selected in the Checkout UI. At most one option may be marked true.
	DefaultOption *bool `form:"default_option" json:"default_option,omitempty"`
}

// Customer selects the balance amount to purchase. Mutually exclusive with `access_schedule`.
type CheckoutSessionItemMetronomeCommitCommitCommitOptionsParams struct {
	// Optionally let the buyer enter a custom access amount.
	CustomAmount *CheckoutSessionItemMetronomeCommitCommitCommitOptionsCustomAmountParams `form:"custom_amount" json:"custom_amount,omitempty"`
	// Volume-based discount tiers.
	DiscountTiers []*CheckoutSessionItemMetronomeCommitCommitCommitOptionsDiscountTierParams `form:"discount_tiers" json:"discount_tiers,omitempty"`
	// When access for the purchased credits ends. Hour-aligned UTC timestamp.
	EndingBefore *string `form:"ending_before" json:"ending_before"`
	// Access-amount presets for the buyer to choose from.
	Options []*CheckoutSessionItemMetronomeCommitCommitCommitOptionsOptionParams `form:"options" json:"options"`
	// When access for the purchased credits starts. Hour-aligned UTC timestamp.
	StartingAt *string `form:"starting_at" json:"starting_at"`
}

// Usage filters that determine what draws down the commit. If multiple specifiers are provided, a product only needs to match one. Mutually exclusive with `applicable_metronome_products` and `applicable_metronome_product_tags`. If `applicable_metronome_products`, `applicable_metronome_product_tags`, and `specifiers` are all omitted, the commit applies to all products. See Metronome's [specifiers](https://docs.metronome.com/api-reference/contracts/edit-a-contract#body-add-commits-items-specifiers).
type CheckoutSessionItemMetronomeCommitCommitSpecifierParams struct {
	// Key-value pairs for presentation group filters.
	PresentationGroupValues map[string]string `form:"presentation_group_values" json:"presentation_group_values,omitempty"`
	// Key-value pairs for pricing group filters.
	PricingGroupValues map[string]string `form:"pricing_group_values" json:"pricing_group_values,omitempty"`
	// Metronome product ID to scope this specifier to.
	ProductID *string `form:"product_id" json:"product_id,omitempty"`
	// Metronome product tags to scope this specifier to. A product matches this filter only if it has all specified tags.
	ProductTags []*string `form:"product_tags" json:"product_tags,omitempty"`
}

// Tax details for this commit. If omitted, Stripe uses the tax code from the Stripe product linked to the Metronome commit product. If there is no linked Stripe product or the Stripe product has no tax code configured, the [preset tax rate on your account](https://docs.stripe.com/api/tax/settings/object#tax_settings_object-defaults-tax_code) will be used. If provided, `tax_code` is required.
type CheckoutSessionItemMetronomeCommitCommitTaxDetailsParams struct {
	// Stripe [tax code](https://docs.stripe.com/tax/tax-codes) for this commit (for example, `txcd_10103000`). If the linked Stripe Product has a tax code, this value must match it.
	TaxCode *string `form:"tax_code" json:"tax_code"`
}

// The list of commits to create for this Metronome contract.
type CheckoutSessionItemMetronomeCommitCommitParams struct {
	// Sets the balance amount and release schedule. Mutually exclusive with `commit_options`.
	AccessSchedule *CheckoutSessionItemMetronomeCommitCommitAccessScheduleParams `form:"access_schedule" json:"access_schedule,omitempty"`
	// Metronome product IDs this commit can be drawn down against. Mutually exclusive with `specifiers`. If `applicable_metronome_products`, `applicable_metronome_product_tags`, and `specifiers` are all omitted, the commit applies to all products. See Metronome's [applicable_product_ids](https://docs.metronome.com/api-reference/contracts/edit-a-contract#body-add-commits-items-applicable-product-ids).
	ApplicableMetronomeProducts []*string `form:"applicable_metronome_products" json:"applicable_metronome_products,omitempty"`
	// Metronome product tags this commit can be drawn down against. A product matches if it has at least one of the specified tags. Mutually exclusive with `specifiers`. If `applicable_metronome_products`, `applicable_metronome_product_tags`, and `specifiers` are all omitted, the commit applies to all products. See Metronome's [applicable_product_tags](https://docs.metronome.com/api-reference/contracts/edit-a-contract#body-add-commits-items-applicable-product-tags).
	ApplicableMetronomeProductTags []*string `form:"applicable_metronome_product_tags" json:"applicable_metronome_product_tags,omitempty"`
	// Customer selects the balance amount to purchase. Mutually exclusive with `access_schedule`.
	CommitOptions *CheckoutSessionItemMetronomeCommitCommitCommitOptionsParams `form:"commit_options" json:"commit_options,omitempty"`
	// The Metronome Custom Pricing Unit credit type ID for this commit, whose access amounts are credit counts. Omit it to price in fiat, where access amounts are in the smallest unit of `price_configuration[currency]`. Fiat credit type IDs are not accepted.
	CreditTypeID *string `form:"credit_type_id" json:"credit_type_id,omitempty"`
	// Key-value pairs forwarded to the Metronome commit's [custom_fields](https://docs.metronome.com/api-reference/contracts/edit-a-contract#body-add-commits-items-custom-fields).
	CustomFields map[string]string `form:"custom_fields" json:"custom_fields,omitempty"`
	// Free-form description. Forwarded to the Metronome commit's description.
	Description *string `form:"description" json:"description,omitempty"`
	// The Metronome product ID for this commit.
	MetronomeProduct *string `form:"metronome_product" json:"metronome_product"`
	// Display name for the commit. Surfaced on the Metronome commit's name.
	Name *string `form:"name" json:"name"`
	// Priority for applying the commit. Lower priority values apply first. Forwarded to Metronome as-is.
	Priority *decimal.Decimal `form:"priority" json:"priority,omitempty"`
	// Specifies which rates are used to draw down the commit. Accepts `commit_rate`, `list_rate`, `COMMIT_RATE`, or `LIST_RATE`.
	RateType *string `form:"rate_type" json:"rate_type,omitempty"`
	// Fraction of unused balance that rolls over on a Metronome contract transition. Must be between `0` and `1`. Forwarded to Metronome as-is.
	RolloverFraction *decimal.Decimal `form:"rollover_fraction" json:"rollover_fraction,omitempty"`
	// Usage filters that determine what draws down the commit. If multiple specifiers are provided, a product only needs to match one. Mutually exclusive with `applicable_metronome_products` and `applicable_metronome_product_tags`. If `applicable_metronome_products`, `applicable_metronome_product_tags`, and `specifiers` are all omitted, the commit applies to all products. See Metronome's [specifiers](https://docs.metronome.com/api-reference/contracts/edit-a-contract#body-add-commits-items-specifiers).
	Specifiers []*CheckoutSessionItemMetronomeCommitCommitSpecifierParams `form:"specifiers" json:"specifiers,omitempty"`
	// Tax details for this commit. If omitted, Stripe uses the tax code from the Stripe product linked to the Metronome commit product. If there is no linked Stripe product or the Stripe product has no tax code configured, the [preset tax rate on your account](https://docs.stripe.com/api/tax/settings/object#tax_settings_object-defaults-tax_code) will be used. If provided, `tax_code` is required.
	TaxDetails *CheckoutSessionItemMetronomeCommitCommitTaxDetailsParams `form:"tax_details" json:"tax_details,omitempty"`
}

// The currency and tax behavior configuration for this commit purchase.
type CheckoutSessionItemMetronomeCommitPriceConfigurationParams struct {
	// The currency for this commit purchase, as an ISO 4217 lowercase string (for example, `usd`).
	Currency *string `form:"currency" json:"currency"`
	// Specifies whether the price is considered inclusive or exclusive of taxes. When omitted and automatic tax is enabled, uses `tax_settings.defaults.tax_behavior`. If no default is set, the request returns an error.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
}

// Configuration for the Metronome commit item.
type CheckoutSessionItemMetronomeCommitParams struct {
	// The list of commits to create for this Metronome contract.
	Commits []*CheckoutSessionItemMetronomeCommitCommitParams `form:"commits" json:"commits"`
	// The Metronome contract ID to associate with this checkout item.
	MetronomeContract *string `form:"metronome_contract" json:"metronome_contract"`
	// The currency and tax behavior configuration for this commit purchase.
	PriceConfiguration *CheckoutSessionItemMetronomeCommitPriceConfigurationParams `form:"price_configuration" json:"price_configuration"`
}

// When set, provides configuration for this item's quantity to be adjusted by the customer during Checkout.
type CheckoutSessionItemOneTimePriceItemAdjustableQuantityParams struct {
	// Set to true if the quantity can be adjusted to any non-negative integer.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The maximum quantity the customer can purchase for the Checkout Session. By default this value is 99. You can specify a value up to 999999.
	Maximum *int64 `form:"maximum" json:"maximum,omitempty"`
	// The minimum quantity the customer must purchase for the Checkout Session. By default this value is 0.
	Minimum *int64 `form:"minimum" json:"minimum,omitempty"`
}

// Tax details for this product, including the [tax code](https://docs.stripe.com/tax/tax-codes) and an optional performance location.
type CheckoutSessionItemOneTimePriceItemPriceDataProductDataTaxDetailsParams struct {
	// A tax location ID. Depending on the [tax code](https://docs.stripe.com/tax/tax-codes), this is required, optional, or not supported.
	PerformanceLocation *string `form:"performance_location" json:"performance_location,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode     *string                                                                             `form:"tax_code" json:"tax_code,omitempty"`
	UnsetFields []CheckoutSessionItemOneTimePriceItemPriceDataProductDataTaxDetailsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionItemOneTimePriceItemPriceDataProductDataTaxDetailsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionItemOneTimePriceItemPriceDataProductDataTaxDetailsParams.
type CheckoutSessionItemOneTimePriceItemPriceDataProductDataTaxDetailsParamsUnsetField string

const (
	CheckoutSessionItemOneTimePriceItemPriceDataProductDataTaxDetailsParamsUnsetFieldTaxCode CheckoutSessionItemOneTimePriceItemPriceDataProductDataTaxDetailsParamsUnsetField = "tax_code"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionItemOneTimePriceItemPriceDataProductDataTaxDetailsParams) AddUnsetField(field CheckoutSessionItemOneTimePriceItemPriceDataProductDataTaxDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
type CheckoutSessionItemOneTimePriceItemPriceDataProductDataParams struct {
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
	TaxDetails *CheckoutSessionItemOneTimePriceItemPriceDataProductDataTaxDetailsParams `form:"tax_details" json:"tax_details,omitempty"`
	// A label that represents units of this product. When set, this will be included in customers' receipts, invoices, Checkout, and the customer portal.
	UnitLabel *string `form:"unit_label" json:"unit_label,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionItemOneTimePriceItemPriceDataProductDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price` or `price_data` is required.
type CheckoutSessionItemOneTimePriceItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to. One of `product` or `product_data` is required.
	Product *string `form:"product" json:"product,omitempty"`
	// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
	ProductData *CheckoutSessionItemOneTimePriceItemPriceDataProductDataParams `form:"product_data" json:"product_data,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-codes-tax-behavior#set-default-tax-behavior) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A non-negative integer in cents (or local equivalent) representing how much to charge. One of `unit_amount` or `unit_amount_decimal` is required.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// The list of items for the one-time price.
type CheckoutSessionItemOneTimePriceItemParams struct {
	// When set, provides configuration for this item's quantity to be adjusted by the customer during Checkout.
	AdjustableQuantity *CheckoutSessionItemOneTimePriceItemAdjustableQuantityParams `form:"adjustable_quantity" json:"adjustable_quantity,omitempty"`
	// The ID of the [Price](https://docs.stripe.com/api/prices). One of `price` or `price_data` is required.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price` or `price_data` is required.
	PriceData *CheckoutSessionItemOneTimePriceItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// Quantity for this item.
	Quantity *int64 `form:"quantity" json:"quantity"`
	// The [tax rates](https://docs.stripe.com/api/tax_rates) which apply to this line item.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
}

// Configuration for the one-time price item.
type CheckoutSessionItemOneTimePriceParams struct {
	// The one-time price's description, meant to be displayable to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// The list of items for the one-time price.
	Items []*CheckoutSessionItemOneTimePriceItemParams `form:"items" json:"items"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionItemOneTimePriceParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Configures when the subscription schedule's billing cycle anchors to a specific day of the week or month.
type CheckoutSessionItemSubscriptionBillingCycleAnchorConfigParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configure behavior for flexible billing mode.
type CheckoutSessionItemSubscriptionBillingModeFlexibleParams struct {
	// Controls how invoices and invoice items display proration amounts and discount amounts.
	ProrationDiscounts *string `form:"proration_discounts" json:"proration_discounts,omitempty"`
}

// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
type CheckoutSessionItemSubscriptionBillingModeParams struct {
	// Configure behavior for flexible billing mode.
	Flexible *CheckoutSessionItemSubscriptionBillingModeFlexibleParams `form:"flexible" json:"flexible,omitempty"`
	// Controls the calculation and orchestration of prorations and invoices for subscriptions. If no value is passed, the default is `flexible`.
	Type *string `form:"type" json:"type"`
}

// When set, provides configuration for this item's quantity to be adjusted by the customer during Checkout.
type CheckoutSessionItemSubscriptionItemAdjustableQuantityParams struct {
	// Set to true if the quantity can be adjusted to any non-negative integer.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The maximum quantity the customer can purchase for the Checkout Session. By default this value is 99. You can specify a value up to 999999.
	Maximum *int64 `form:"maximum" json:"maximum,omitempty"`
	// The minimum quantity the customer must purchase for the Checkout Session. By default this value is 0.
	Minimum *int64 `form:"minimum" json:"minimum,omitempty"`
}

// The [Trial Offer](https://docs.stripe.com/api/product-catalog/trial-offer?api-version=2026-03-25.preview) to apply to this subscription item. One of `price`, `price_data` or `current_trial` is required.
type CheckoutSessionItemSubscriptionItemCurrentTrialParams struct {
	// The ID of the [Trial Offer](https://docs.stripe.com/api/product-catalog/trial-offer?api-version=2026-03-25.preview).
	TrialOffer *string `form:"trial_offer" json:"trial_offer"`
}

// Tax details for this product, including the [tax code](https://docs.stripe.com/tax/tax-codes) and an optional performance location.
type CheckoutSessionItemSubscriptionItemPriceDataProductDataTaxDetailsParams struct {
	// A tax location ID. Depending on the [tax code](https://docs.stripe.com/tax/tax-codes), this is required, optional, or not supported.
	PerformanceLocation *string `form:"performance_location" json:"performance_location,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode     *string                                                                             `form:"tax_code" json:"tax_code,omitempty"`
	UnsetFields []CheckoutSessionItemSubscriptionItemPriceDataProductDataTaxDetailsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionItemSubscriptionItemPriceDataProductDataTaxDetailsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionItemSubscriptionItemPriceDataProductDataTaxDetailsParams.
type CheckoutSessionItemSubscriptionItemPriceDataProductDataTaxDetailsParamsUnsetField string

const (
	CheckoutSessionItemSubscriptionItemPriceDataProductDataTaxDetailsParamsUnsetFieldTaxCode CheckoutSessionItemSubscriptionItemPriceDataProductDataTaxDetailsParamsUnsetField = "tax_code"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionItemSubscriptionItemPriceDataProductDataTaxDetailsParams) AddUnsetField(field CheckoutSessionItemSubscriptionItemPriceDataProductDataTaxDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
type CheckoutSessionItemSubscriptionItemPriceDataProductDataParams struct {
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
	TaxDetails *CheckoutSessionItemSubscriptionItemPriceDataProductDataTaxDetailsParams `form:"tax_details" json:"tax_details,omitempty"`
	// A label that represents units of this product. When set, this will be included in customers' receipts, invoices, Checkout, and the customer portal.
	UnitLabel *string `form:"unit_label" json:"unit_label,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionItemSubscriptionItemPriceDataProductDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The recurring components of a price such as `interval` and `interval_count`.
type CheckoutSessionItemSubscriptionItemPriceDataRecurringParams struct {
	// Specifies billing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between subscription billings. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of three years interval allowed (3 years, 36 months, or 156 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price`, `price_data` or `current_trial` is required.
type CheckoutSessionItemSubscriptionItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to. One of `product` or `product_data` is required.
	Product *string `form:"product" json:"product,omitempty"`
	// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
	ProductData *CheckoutSessionItemSubscriptionItemPriceDataProductDataParams `form:"product_data" json:"product_data,omitempty"`
	// The recurring components of a price such as `interval` and `interval_count`.
	Recurring *CheckoutSessionItemSubscriptionItemPriceDataRecurringParams `form:"recurring" json:"recurring,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-codes-tax-behavior#set-default-tax-behavior) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A non-negative integer in cents (or local equivalent) representing how much to charge. One of `unit_amount` or `unit_amount_decimal` is required.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// The list of items for the subscription.
type CheckoutSessionItemSubscriptionItemParams struct {
	// When set, provides configuration for this item's quantity to be adjusted by the customer during Checkout.
	AdjustableQuantity *CheckoutSessionItemSubscriptionItemAdjustableQuantityParams `form:"adjustable_quantity" json:"adjustable_quantity,omitempty"`
	// The [Trial Offer](https://docs.stripe.com/api/product-catalog/trial-offer?api-version=2026-03-25.preview) to apply to this subscription item. One of `price`, `price_data` or `current_trial` is required.
	CurrentTrial *CheckoutSessionItemSubscriptionItemCurrentTrialParams `form:"current_trial" json:"current_trial,omitempty"`
	// The ID of the [Price](https://docs.stripe.com/api/prices). One of `price`, `price_data` or `current_trial` is required.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price`, `price_data` or `current_trial` is required.
	PriceData *CheckoutSessionItemSubscriptionItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// Quantity for this item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The [tax rates](https://docs.stripe.com/api/tax_rates) which apply to this line item.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
}

// Specifies an interval for how often to bill for any pending invoice items.
type CheckoutSessionItemSubscriptionPendingInvoiceItemIntervalParams struct {
	// Specifies invoicing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between invoices. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Defines how the subscription should behave when the user's free trial ends.
type CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorParams struct {
	// Indicates how the subscription's billing cycle anchor is reset when a trial ends. Defaults to `now`.
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Indicates how the subscription should change when the trial ends if the user did not provide a payment method.
	MissingPaymentMethod *string `form:"missing_payment_method" json:"missing_payment_method"`
}

// Settings related to subscription trials.
type CheckoutSessionItemSubscriptionTrialSettingsParams struct {
	// Defines how the subscription should behave when the user's free trial ends.
	EndBehavior *CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorParams `form:"end_behavior" json:"end_behavior"`
}

// Configuration for the subscription item.
type CheckoutSessionItemSubscriptionParams struct {
	// A past timestamp to backdate the subscription's start date to.
	BackdateStartDate *int64 `form:"backdate_start_date" json:"backdate_start_date,omitempty"`
	// Configures when the subscription schedule's billing cycle anchors to a specific day of the week or month.
	BillingCycleAnchorConfig *CheckoutSessionItemSubscriptionBillingCycleAnchorConfigParams `form:"billing_cycle_anchor_config" json:"billing_cycle_anchor_config,omitempty"`
	// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
	BillingMode *CheckoutSessionItemSubscriptionBillingModeParams `form:"billing_mode" json:"billing_mode,omitempty"`
	// The subscription's description, meant to be displayable to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// The list of items for the subscription.
	Items []*CheckoutSessionItemSubscriptionItemParams `form:"items" json:"items"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Specifies an interval for how often to bill for any pending invoice items.
	PendingInvoiceItemInterval *CheckoutSessionItemSubscriptionPendingInvoiceItemIntervalParams `form:"pending_invoice_item_interval" json:"pending_invoice_item_interval,omitempty"`
	// Determines how to handle prorations resulting from the `billing_cycle_anchor`. If no value is passed, the default is `create_prorations`.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// Unix timestamp representing the end of the trial period the customer will get before being charged for the first time. Has to be at least 48 hours in the future.
	TrialEnd *int64 `form:"trial_end" json:"trial_end,omitempty"`
	// Integer representing the number of trial period days before the customer is charged for the first time. Has to be at least 1.
	TrialPeriodDays *int64 `form:"trial_period_days" json:"trial_period_days,omitempty"`
	// Settings related to subscription trials.
	TrialSettings *CheckoutSessionItemSubscriptionTrialSettingsParams `form:"trial_settings" json:"trial_settings,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionItemSubscriptionParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// A list of items the customer will purchase.
type CheckoutSessionItemParams struct {
	// Configuration for the Metronome commit item.
	MetronomeCommit *CheckoutSessionItemMetronomeCommitParams `form:"metronome_commit" json:"metronome_commit,omitempty"`
	// Configuration for the one-time price item.
	OneTimePrice *CheckoutSessionItemOneTimePriceParams `form:"one_time_price" json:"one_time_price,omitempty"`
	// Configuration for the subscription item.
	Subscription *CheckoutSessionItemSubscriptionParams `form:"subscription" json:"subscription,omitempty"`
	// The type of item.
	Type *string `form:"type" json:"type"`
}

// When set, provides configuration for this item's quantity to be adjusted by the customer during Checkout.
type CheckoutSessionLineItemAdjustableQuantityParams struct {
	// Set to true if the quantity can be adjusted to any positive integer. Setting to false will remove any previously specified constraints on quantity.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The maximum quantity the customer can purchase for the Checkout Session. By default this value is 99. You can specify a value up to 999999.
	Maximum *int64 `form:"maximum" json:"maximum,omitempty"`
	// The minimum quantity the customer must purchase for the Checkout Session. By default this value is 0.
	Minimum *int64 `form:"minimum" json:"minimum,omitempty"`
}

// Tax details for this product, including the [tax code](https://docs.stripe.com/tax/tax-codes) and an optional performance location.
type CheckoutSessionLineItemPriceDataProductDataTaxDetailsParams struct {
	// A tax location ID. Depending on the [tax code](https://docs.stripe.com/tax/tax-codes), this is required, optional, or not supported.
	PerformanceLocation *string `form:"performance_location" json:"performance_location,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode     *string                                                                 `form:"tax_code" json:"tax_code,omitempty"`
	UnsetFields []CheckoutSessionLineItemPriceDataProductDataTaxDetailsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionLineItemPriceDataProductDataTaxDetailsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionLineItemPriceDataProductDataTaxDetailsParams.
type CheckoutSessionLineItemPriceDataProductDataTaxDetailsParamsUnsetField string

const (
	CheckoutSessionLineItemPriceDataProductDataTaxDetailsParamsUnsetFieldTaxCode CheckoutSessionLineItemPriceDataProductDataTaxDetailsParamsUnsetField = "tax_code"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionLineItemPriceDataProductDataTaxDetailsParams) AddUnsetField(field CheckoutSessionLineItemPriceDataProductDataTaxDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
type CheckoutSessionLineItemPriceDataProductDataParams struct {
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
	TaxDetails *CheckoutSessionLineItemPriceDataProductDataTaxDetailsParams `form:"tax_details" json:"tax_details,omitempty"`
	// A label that represents units of this product. When set, this will be included in customers' receipts, invoices, Checkout, and the customer portal.
	UnitLabel *string `form:"unit_label" json:"unit_label,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionLineItemPriceDataProductDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The recurring components of a price such as `interval` and `interval_count`.
type CheckoutSessionLineItemPriceDataRecurringParams struct {
	// Specifies billing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between subscription billings. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of three years interval allowed (3 years, 36 months, or 156 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline, for [dynamic pricing](https://docs.stripe.com/products-prices/how-products-and-prices-work#inline-pricing) when the amount isn't known ahead of time. One of `price` or `price_data` is required when creating a new line item.
type CheckoutSessionLineItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to. One of `product` or `product_data` is required.
	Product *string `form:"product" json:"product,omitempty"`
	// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
	ProductData *CheckoutSessionLineItemPriceDataProductDataParams `form:"product_data" json:"product_data,omitempty"`
	// The recurring components of a price such as `interval` and `interval_count`.
	Recurring *CheckoutSessionLineItemPriceDataRecurringParams `form:"recurring" json:"recurring,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-codes-tax-behavior#set-default-tax-behavior) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A non-negative integer in cents (or local equivalent) representing how much to charge. One of `unit_amount` or `unit_amount_decimal` is required.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// A list of items the customer is purchasing. Use this parameter to pass one-time or recurring [Prices](https://docs.stripe.com/api/prices). The parameter is required for `payment` and `subscription` mode.
//
// For `payment` mode, there is a maximum of 100 line items, however it is recommended to consolidate line items if there are more than a few dozen.
//
// For `subscription` mode, there is a maximum of 20 line items with recurring Prices and 20 line items with one-time Prices. Line items with one-time Prices will be on the initial invoice only.
type CheckoutSessionLineItemParams struct {
	// When set, provides configuration for this item's quantity to be adjusted by the customer during Checkout.
	AdjustableQuantity *CheckoutSessionLineItemAdjustableQuantityParams `form:"adjustable_quantity" json:"adjustable_quantity,omitempty"`
	// ID of an existing line item.
	ID *string `form:"id" json:"id,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The ID of the [Price](https://docs.stripe.com/api/prices) or [Plan](https://docs.stripe.com/api/plans) object. One of `price` or `price_data` is required.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline, for [dynamic pricing](https://docs.stripe.com/products-prices/how-products-and-prices-work#inline-pricing) when the amount isn't known ahead of time. One of `price` or `price_data` is required when creating a new line item.
	PriceData *CheckoutSessionLineItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// The quantity of the line item being purchased. Quantity should not be defined when `recurring.usage_type=metered`.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The [tax rates](https://docs.stripe.com/api/tax_rates) which apply to this line item.
	TaxRates    []*string                                 `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []CheckoutSessionLineItemParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionLineItemParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionLineItemParams.
type CheckoutSessionLineItemParamsUnsetField string

const (
	CheckoutSessionLineItemParamsUnsetFieldMetadata CheckoutSessionLineItemParamsUnsetField = "metadata"
	CheckoutSessionLineItemParamsUnsetFieldTaxRates CheckoutSessionLineItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionLineItemParams) AddUnsetField(field CheckoutSessionLineItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionLineItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Settings for Managed Payments for this Checkout Session and resulting [PaymentIntents](https://docs.stripe.com/api/payment_intents/object), [Invoices](https://docs.stripe.com/api/invoices/object), and [Subscriptions](https://docs.stripe.com/api/subscriptions/object).
type CheckoutSessionManagedPaymentsParams struct {
	// Set to `true` to enable [Managed Payments](https://docs.stripe.com/payments/managed-payments), Stripe's merchant of record solution, for this session.
	Enabled *bool `form:"enabled" json:"enabled,omitempty"`
}

// Information used when sending conversions to an advertising platform.
type CheckoutSessionMarketingAttributionAdConversionParams struct {
	// Whether the customer consented to sending conversion data to an advertising platform.
	ConsentCollected *bool `form:"consent_collected" json:"consent_collected"`
	// The URL of the web page where the customer converted.
	SourceURL *string `form:"source_url" json:"source_url,omitempty"`
	// The user agent of the browser where the customer converted.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Advertising attribution information for this Checkout Session. Up to 10 attributions are supported.
type CheckoutSessionMarketingAttributionParams struct {
	// Information used when sending conversions to an advertising platform.
	AdConversion *CheckoutSessionMarketingAttributionAdConversionParams `form:"ad_conversion" json:"ad_conversion,omitempty"`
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

// Controls settings applied for collecting the customer's business name on the session.
type CheckoutSessionNameCollectionBusinessParams struct {
	// Enable business name collection on the Checkout Session. Defaults to `false`.
	Enabled *bool `form:"enabled" json:"enabled"`
	// Whether the customer is required to provide a business name before completing the Checkout Session. Defaults to `false`.
	Optional *bool `form:"optional" json:"optional,omitempty"`
}

// Controls settings applied for collecting the customer's individual name on the session.
type CheckoutSessionNameCollectionIndividualParams struct {
	// Enable individual name collection on the Checkout Session. Defaults to `false`.
	Enabled *bool `form:"enabled" json:"enabled"`
	// Whether the customer is required to provide their name before completing the Checkout Session. Defaults to `false`.
	Optional *bool `form:"optional" json:"optional,omitempty"`
}

// Controls name collection settings for the session.
//
// You can configure Checkout to collect your customers' business names, individual names, or both. Each name field can be either required or optional.
//
// If a [Customer](https://docs.stripe.com/api/customers) is created or provided, the names can be saved to the Customer object as well.
type CheckoutSessionNameCollectionParams struct {
	// Controls settings applied for collecting the customer's business name on the session.
	Business *CheckoutSessionNameCollectionBusinessParams `form:"business" json:"business,omitempty"`
	// Controls settings applied for collecting the customer's individual name on the session.
	Individual *CheckoutSessionNameCollectionIndividualParams `form:"individual" json:"individual,omitempty"`
}

// When set, provides configuration for the customer to adjust the quantity of the line item created when a customer chooses to add this optional item to their order.
type CheckoutSessionOptionalItemAdjustableQuantityParams struct {
	// Set to true if the quantity can be adjusted to any non-negative integer.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The maximum quantity of this item the customer can purchase. By default this value is 99. You can specify a value up to 999999.
	Maximum *int64 `form:"maximum" json:"maximum,omitempty"`
	// The minimum quantity of this item the customer must purchase, if they choose to purchase it. Because this item is optional, the customer will always be able to remove it from their order, even if the `minimum` configured here is greater than 0. By default this value is 0.
	Minimum *int64 `form:"minimum" json:"minimum,omitempty"`
}

// A list of optional items the customer can add to their order at checkout. Use this parameter to pass one-time or recurring [Prices](https://docs.stripe.com/api/prices).
//
// There is a maximum of 10 optional items allowed on a Checkout Session, and the existing limits on the number of line items allowed on a Checkout Session apply to the combined number of line items and optional items.
//
// For `payment` mode, there is a maximum of 100 combined line items and optional items, however it is recommended to consolidate items if there are more than a few dozen.
//
// For `subscription` mode, there is a maximum of 20 line items and optional items with recurring Prices and 20 line items and optional items with one-time Prices.
//
// You can't set this parameter if `ui_mode` is `elements` or `form`.
type CheckoutSessionOptionalItemParams struct {
	// When set, provides configuration for the customer to adjust the quantity of the line item created when a customer chooses to add this optional item to their order.
	AdjustableQuantity *CheckoutSessionOptionalItemAdjustableQuantityParams `form:"adjustable_quantity" json:"adjustable_quantity,omitempty"`
	// The ID of the [Price](https://docs.stripe.com/api/prices) or [Plan](https://docs.stripe.com/api/plans) object.
	Price *string `form:"price" json:"price"`
	// The initial quantity of the line item created when a customer chooses to add this optional item to their order.
	Quantity *int64 `form:"quantity" json:"quantity"`
}

// The parameters used to automatically create a Transfer when the payment succeeds.
// For more information, see the PaymentIntents [use case for connected accounts](https://docs.stripe.com/payments/connected-accounts).
type CheckoutSessionPaymentIntentDataTransferDataParams struct {
	// The amount that will be transferred automatically when a charge succeeds.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// If specified, successful charges will be attributed to the destination
	// account for tax reporting, and the funds from charges will be transferred
	// to the destination account. The ID of the resulting transfer will be
	// returned on the successful charge's `transfer` field.
	Destination *string `form:"destination" json:"destination"`
}

// A subset of parameters to be passed to PaymentIntent creation for Checkout Sessions in `payment` mode.
type CheckoutSessionPaymentIntentDataParams struct {
	// The amount of the application fee (if any) that will be requested to be applied to the payment and transferred to the application owner's Stripe account. The amount of the application fee collected will be capped at the total amount captured. For more information, see the PaymentIntents [use case for connected accounts](https://docs.stripe.com/payments/connected-accounts).
	ApplicationFeeAmount *int64 `form:"application_fee_amount" json:"application_fee_amount,omitempty"`
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users. Pass an empty string to clear a previously configured value.
	Description *string `form:"description" json:"description,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The Stripe account ID for which these funds are intended. For details,
	// see the PaymentIntents [use case for connected
	// accounts](https://docs.stripe.com/docs/payments/connected-accounts).
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// Email address that the receipt for the resulting payment will be sent to. If `receipt_email` is specified for a payment in live mode, a receipt will be sent regardless of your [email settings](https://dashboard.stripe.com/account/emails). Pass an empty string to clear a previously configured recipient.
	ReceiptEmail *string `form:"receipt_email" json:"receipt_email,omitempty"`
	// Indicates that you intend to [make future payments](https://docs.stripe.com/payments/payment-intents#future-usage) with the payment method collected by this Checkout Session.
	//
	// When setting this to `on_session`, Checkout will show a notice to the customer that their payment details will be saved.
	//
	// When setting this to `off_session`, Checkout will show a notice to the customer that their payment details will be saved and used for future payments.
	//
	// If a Customer has been provided or Checkout creates a new Customer, Checkout will attach the payment method to the Customer.
	//
	// If Checkout does not create a Customer, the payment method is not attached to a Customer. To reuse the payment method, you can retrieve it from the Checkout Session's PaymentIntent.
	//
	// When processing card payments, Checkout also uses `setup_future_usage` to dynamically optimize your payment flow and comply with regional legislation and network rules, such as SCA.
	//
	// You must wrap any Checkout Session update that mutates `setup_future_usage` in [`runServerUpdate`](https://docs.stripe.com/js/custom_checkout/run_server_update) and await it before continuing with the payment.
	// Pass an empty string to remove a previously supplied configuration.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Shipping information for this payment.
	Shipping *ShippingDetailsParams `form:"shipping" json:"shipping,omitempty"`
	// Text that appears on the customer's statement as the statement descriptor for a non-card charge. This value overrides the account's default statement descriptor. For information about requirements, including the 22-character limit, see [the Statement Descriptor docs](https://docs.stripe.com/get-started/account/statement-descriptors).
	//
	// Setting this value for a card charge returns an error. For card charges, set the [statement_descriptor_suffix](https://docs.stripe.com/get-started/account/statement-descriptors#dynamic) instead.
	//  Pass an empty string to clear a previously configured value.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// Provides information about a card charge. Concatenated to the account's [statement descriptor prefix](https://docs.stripe.com/get-started/account/statement-descriptors#static) to form the complete statement descriptor that appears on the customer's statement.
	//  Pass an empty string to clear a previously configured value.
	StatementDescriptorSuffix *string `form:"statement_descriptor_suffix" json:"statement_descriptor_suffix,omitempty"`
	// The parameters used to automatically create a Transfer when the payment succeeds.
	// For more information, see the PaymentIntents [use case for connected accounts](https://docs.stripe.com/payments/connected-accounts).
	TransferData *CheckoutSessionPaymentIntentDataTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	// A string that identifies the resulting payment as part of a group. See the PaymentIntents [use case for connected accounts](https://docs.stripe.com/connect/separate-charges-and-transfers) for details.
	TransferGroup *string                                            `form:"transfer_group" json:"transfer_group,omitempty"`
	UnsetFields   []CheckoutSessionPaymentIntentDataParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionPaymentIntentDataParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionPaymentIntentDataParams.
type CheckoutSessionPaymentIntentDataParamsUnsetField string

const (
	CheckoutSessionPaymentIntentDataParamsUnsetFieldDescription               CheckoutSessionPaymentIntentDataParamsUnsetField = "description"
	CheckoutSessionPaymentIntentDataParamsUnsetFieldMetadata                  CheckoutSessionPaymentIntentDataParamsUnsetField = "metadata"
	CheckoutSessionPaymentIntentDataParamsUnsetFieldReceiptEmail              CheckoutSessionPaymentIntentDataParamsUnsetField = "receipt_email"
	CheckoutSessionPaymentIntentDataParamsUnsetFieldSetupFutureUsage          CheckoutSessionPaymentIntentDataParamsUnsetField = "setup_future_usage"
	CheckoutSessionPaymentIntentDataParamsUnsetFieldStatementDescriptor       CheckoutSessionPaymentIntentDataParamsUnsetField = "statement_descriptor"
	CheckoutSessionPaymentIntentDataParamsUnsetFieldStatementDescriptorSuffix CheckoutSessionPaymentIntentDataParamsUnsetField = "statement_descriptor_suffix"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionPaymentIntentDataParams) AddUnsetField(field CheckoutSessionPaymentIntentDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionPaymentIntentDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// This parameter allows you to set some attributes on the payment method created during a Checkout session.
type CheckoutSessionPaymentMethodDataParams struct {
	// Allow redisplay will be set on the payment method on confirmation and indicates whether this payment method can be shown again to the customer in a checkout flow. Only set this field if you wish to override the allow_redisplay value determined by Checkout.
	AllowRedisplay *string `form:"allow_redisplay" json:"allow_redisplay,omitempty"`
}

// Additional fields for Mandate creation
type CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsParams struct {
	// A URL for custom mandate text to render during confirmation step.
	// The URL will be rendered with additional GET parameters `payment_intent` and `payment_intent_client_secret` when confirming a Payment Intent,
	// or `setup_intent` and `setup_intent_client_secret` when confirming a Setup Intent.
	CustomMandateURL *string `form:"custom_mandate_url" json:"custom_mandate_url,omitempty"`
	// List of Stripe products where this mandate can be selected automatically. Only usable in `setup` mode.
	DefaultFor []*string `form:"default_for" json:"default_for,omitempty"`
	// Description of the mandate interval. Only required if 'payment_schedule' parameter is 'interval' or 'combined'.
	IntervalDescription *string `form:"interval_description" json:"interval_description,omitempty"`
	// Payment schedule for the mandate.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// Transaction type of the mandate.
	TransactionType *string                                                                      `form:"transaction_type" json:"transaction_type,omitempty"`
	UnsetFields     []CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsParams.
type CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField string

const (
	CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetFieldCustomMandateURL CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField = "custom_mandate_url"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsParams) AddUnsetField(field CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// contains details about the ACSS Debit payment method options. You can't set this parameter if `ui_mode` is `elements`.
type CheckoutSessionPaymentMethodOptionsACSSDebitParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies). This is only accepted for Checkout Sessions in `setup` mode.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Additional fields for Mandate creation
	MandateOptions *CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate *string `form:"target_date" json:"target_date,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// contains details about the Affirm payment method options.
type CheckoutSessionPaymentMethodOptionsAffirmParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Afterpay Clearpay payment method options.
type CheckoutSessionPaymentMethodOptionsAfterpayClearpayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Alipay payment method options.
type CheckoutSessionPaymentMethodOptionsAlipayParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Alma payment method options.
type CheckoutSessionPaymentMethodOptionsAlmaParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
}

// contains details about the AmazonPay payment method options.
type CheckoutSessionPaymentMethodOptionsAmazonPayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the AU Becs Debit payment method options.
type CheckoutSessionPaymentMethodOptionsAUBECSDebitParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate *string `form:"target_date" json:"target_date,omitempty"`
}

// Additional fields for Mandate creation
type CheckoutSessionPaymentMethodOptionsBACSDebitMandateOptionsParams struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'DDIC' or 'STRIPE'.
	ReferencePrefix *string                                                                      `form:"reference_prefix" json:"reference_prefix,omitempty"`
	UnsetFields     []CheckoutSessionPaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionPaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionPaymentMethodOptionsBACSDebitMandateOptionsParams.
type CheckoutSessionPaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField string

const (
	CheckoutSessionPaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetFieldReferencePrefix CheckoutSessionPaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField = "reference_prefix"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionPaymentMethodOptionsBACSDebitMandateOptionsParams) AddUnsetField(field CheckoutSessionPaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// contains details about the Bacs Debit payment method options.
type CheckoutSessionPaymentMethodOptionsBACSDebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *CheckoutSessionPaymentMethodOptionsBACSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate         *string `form:"target_date" json:"target_date,omitempty"`
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// contains details about the Bancontact payment method options.
type CheckoutSessionPaymentMethodOptionsBancontactParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Billie payment method options.
type CheckoutSessionPaymentMethodOptionsBillieParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
}

// Additional fields for mandate creation.
type CheckoutSessionPaymentMethodOptionsBizumMandateOptionsParams struct{}

// contains details about the Bizum payment method options.
type CheckoutSessionPaymentMethodOptionsBizumParams struct {
	// Additional fields for mandate creation.
	MandateOptions *CheckoutSessionPaymentMethodOptionsBizumMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Additional fields for Mandate creation
type CheckoutSessionPaymentMethodOptionsBLIKMandateOptionsParams struct {
	// Date when the mandate expires and no further payments will be charged. If not provided, the mandate will be set to be indefinite.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
}

// contains details about the BLIK payment method options.
type CheckoutSessionPaymentMethodOptionsBLIKParams struct {
	// Additional fields for Mandate creation
	MandateOptions *CheckoutSessionPaymentMethodOptionsBLIKMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string                                                   `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []CheckoutSessionPaymentMethodOptionsBLIKParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionPaymentMethodOptionsBLIKParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionPaymentMethodOptionsBLIKParams.
type CheckoutSessionPaymentMethodOptionsBLIKParamsUnsetField string

const (
	CheckoutSessionPaymentMethodOptionsBLIKParamsUnsetFieldSetupFutureUsage CheckoutSessionPaymentMethodOptionsBLIKParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionPaymentMethodOptionsBLIKParams) AddUnsetField(field CheckoutSessionPaymentMethodOptionsBLIKParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// contains details about the Boleto payment method options.
type CheckoutSessionPaymentMethodOptionsBoletoParams struct {
	// The number of calendar days before a Boleto voucher expires. For example, if you create a Boleto voucher on Monday and you set expires_after_days to 2, the Boleto invoice will expire on Wednesday at 23:59 America/Sao_Paulo time.
	ExpiresAfterDays *int64 `form:"expires_after_days" json:"expires_after_days,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Installment options for card payments
type CheckoutSessionPaymentMethodOptionsCardInstallmentsParams struct {
	// Setting to true enables installments for this Checkout Session.
	// Setting to false will prevent any installment plan from applying to a payment.
	Enabled *bool `form:"enabled" json:"enabled,omitempty"`
}

// Configuration options for setting up an eMandate for cards issued in India.
type CheckoutSessionPaymentMethodOptionsCardMandateOptionsParams struct {
	// Maximum or fixed amount for future payments, specified in the Checkout Session's integration currency.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription. If not provided, the mandate will be active until canceled. If provided, end date should be after start date.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
	// Specifies payment frequency. One of `day`, `week`, `month`, `year`, or `sporadic`.
	Interval *string `form:"interval" json:"interval,omitempty"`
	// The number of intervals between payments. For example, `interval=month` and `interval_count=3` indicates one payment every three months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks). This parameter is optional when `interval=sporadic`.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
	// Unique identifier for the mandate or subscription.
	Reference *string `form:"reference" json:"reference,omitempty"`
	// Start date of the mandate or subscription. Start date should not be lesser than yesterday.
	StartDate *int64 `form:"start_date" json:"start_date,omitempty"`
	// Specifies the type of mandates supported. Possible values are `india`.
	SupportedTypes []*string `form:"supported_types" json:"supported_types,omitempty"`
}

// Restrictions to apply to the card payment method. For example, you can block specific card brands. You can't set this parameter if `ui_mode` is `elements`.
type CheckoutSessionPaymentMethodOptionsCardRestrictionsParams struct {
	// The card brands to block. If a customer enters or selects a card belonging to a blocked brand, they can't complete the payment.
	BrandsBlocked []*string `form:"brands_blocked" json:"brands_blocked,omitempty"`
	// Card funding types to block for this Checkout Session. Supported values are `credit`, `debit`, and `prepaid`.
	FundingTypesBlocked []*string `form:"funding_types_blocked" json:"funding_types_blocked,omitempty"`
}

// contains details about the Card payment method options.
type CheckoutSessionPaymentMethodOptionsCardParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Installment options for card payments
	Installments *CheckoutSessionPaymentMethodOptionsCardInstallmentsParams `form:"installments" json:"installments,omitempty"`
	// Configuration options for setting up an eMandate for cards issued in India.
	MandateOptions *CheckoutSessionPaymentMethodOptionsCardMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Request ability to [capture beyond the standard authorization validity window](https://docs.stripe.com/payments/extended-authorization) for this CheckoutSession.
	RequestDecrementalAuthorization *string `form:"request_decremental_authorization" json:"request_decremental_authorization,omitempty"`
	// Request ability to [capture beyond the standard authorization validity window](https://docs.stripe.com/payments/extended-authorization) for this CheckoutSession.
	RequestExtendedAuthorization *string `form:"request_extended_authorization" json:"request_extended_authorization,omitempty"`
	// Request ability to [increment the authorization](https://docs.stripe.com/payments/incremental-authorization) for this CheckoutSession.
	RequestIncrementalAuthorization *string `form:"request_incremental_authorization" json:"request_incremental_authorization,omitempty"`
	// Request ability to make [multiple captures](https://docs.stripe.com/payments/multicapture) for this CheckoutSession.
	RequestMulticapture *string `form:"request_multicapture" json:"request_multicapture,omitempty"`
	// Request ability to [overcapture](https://docs.stripe.com/payments/overcapture) for this CheckoutSession.
	RequestOvercapture *string `form:"request_overcapture" json:"request_overcapture,omitempty"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. If not provided, this value defaults to `automatic`. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure *string `form:"request_three_d_secure" json:"request_three_d_secure,omitempty"`
	// Restrictions to apply to the card payment method. For example, you can block specific card brands. You can't set this parameter if `ui_mode` is `elements`.
	Restrictions *CheckoutSessionPaymentMethodOptionsCardRestrictionsParams `form:"restrictions" json:"restrictions,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Provides information about a card payment that customers see on their statements. Concatenated with the Kana prefix (shortened Kana descriptor) or Kana statement descriptor that's set on the account to form the complete statement descriptor. Maximum 22 characters. On card statements, the *concatenation* of both prefix and suffix (including separators) will appear truncated to 22 characters.
	StatementDescriptorSuffixKana *string `form:"statement_descriptor_suffix_kana" json:"statement_descriptor_suffix_kana,omitempty"`
	// Provides information about a card payment that customers see on their statements. Concatenated with the Kanji prefix (shortened Kanji descriptor) or Kanji statement descriptor that's set on the account to form the complete statement descriptor. Maximum 17 characters. On card statements, the *concatenation* of both prefix and suffix (including separators) will appear truncated to 17 characters.
	StatementDescriptorSuffixKanji *string `form:"statement_descriptor_suffix_kanji" json:"statement_descriptor_suffix_kanji,omitempty"`
}

// contains details about the Cashapp Pay payment method options.
type CheckoutSessionPaymentMethodOptionsCashAppParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Crypto payment method options.
type CheckoutSessionPaymentMethodOptionsCryptoParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Configuration for eu_bank_transfer funding type.
type CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country *string `form:"country" json:"country"`
}

// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
type CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferParams struct {
	// Configuration for eu_bank_transfer funding type.
	EUBankTransfer *CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams `form:"eu_bank_transfer" json:"eu_bank_transfer,omitempty"`
	// List of address types that should be returned in the financial_addresses response. If not specified, all valid types will be returned.
	//
	// Permitted values include: `sort_code`, `zengin`, `iban`, or `spei`.
	RequestedAddressTypes []*string `form:"requested_address_types" json:"requested_address_types,omitempty"`
	// The list of bank transfer types that this PaymentIntent is allowed to use for funding.
	Type *string `form:"type" json:"type"`
}

// contains details about the Customer Balance payment method options.
type CheckoutSessionPaymentMethodOptionsCustomerBalanceParams struct {
	// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
	BankTransfer *CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferParams `form:"bank_transfer" json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType *string `form:"funding_type" json:"funding_type,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the DemoPay payment method options.
type CheckoutSessionPaymentMethodOptionsDemoPayParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the EPS payment method options.
type CheckoutSessionPaymentMethodOptionsEPSParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the FPX payment method options.
type CheckoutSessionPaymentMethodOptionsFPXParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Giropay payment method options.
type CheckoutSessionPaymentMethodOptionsGiropayParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Grabpay payment method options.
type CheckoutSessionPaymentMethodOptionsGrabpayParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Ideal payment method options.
type CheckoutSessionPaymentMethodOptionsIDEALParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Kakao Pay payment method options.
type CheckoutSessionPaymentMethodOptionsKakaoPayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Describes the upcoming charge for this subscription.
type CheckoutSessionPaymentMethodOptionsKlarnaSubscriptionNextBillingParams struct {
	// The amount of the next charge for the subscription.
	Amount *int64 `form:"amount" json:"amount"`
	// The date of the next charge for the subscription in YYYY-MM-DD format.
	Date *string `form:"date" json:"date"`
}

// Subscription details if the Checkout Session sets up a future subscription.
type CheckoutSessionPaymentMethodOptionsKlarnaSubscriptionParams struct {
	// Unit of time between subscription charges.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals (specified in the `interval` attribute) between subscription charges. For example, `interval=month` and `interval_count=3` charges every 3 months.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
	// Name for subscription.
	Name *string `form:"name" json:"name,omitempty"`
	// Describes the upcoming charge for this subscription.
	NextBilling *CheckoutSessionPaymentMethodOptionsKlarnaSubscriptionNextBillingParams `form:"next_billing" json:"next_billing"`
	// A non-customer-facing reference to correlate subscription charges in the Klarna app. Use a value that persists across subscription charges.
	Reference *string `form:"reference" json:"reference"`
}

// contains details about the Klarna payment method options.
type CheckoutSessionPaymentMethodOptionsKlarnaParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Subscription details if the Checkout Session sets up a future subscription.
	Subscriptions []*CheckoutSessionPaymentMethodOptionsKlarnaSubscriptionParams `form:"subscriptions" json:"subscriptions,omitempty"`
	UnsetFields   []CheckoutSessionPaymentMethodOptionsKlarnaParamsUnsetField    `form:"-" json:"-"`
}

// CheckoutSessionPaymentMethodOptionsKlarnaParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionPaymentMethodOptionsKlarnaParams.
type CheckoutSessionPaymentMethodOptionsKlarnaParamsUnsetField string

const (
	CheckoutSessionPaymentMethodOptionsKlarnaParamsUnsetFieldSubscriptions CheckoutSessionPaymentMethodOptionsKlarnaParamsUnsetField = "subscriptions"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionPaymentMethodOptionsKlarnaParams) AddUnsetField(field CheckoutSessionPaymentMethodOptionsKlarnaParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// contains details about the Konbini payment method options.
type CheckoutSessionPaymentMethodOptionsKonbiniParams struct {
	// The number of calendar days (between 1 and 60) after which Konbini payment instructions will expire. For example, if a PaymentIntent is confirmed with Konbini and `expires_after_days` set to 2 on Monday JST, the instructions will expire on Wednesday 23:59:59 JST. Defaults to 3 days.
	ExpiresAfterDays *int64 `form:"expires_after_days" json:"expires_after_days,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Korean card payment method options.
type CheckoutSessionPaymentMethodOptionsKrCardParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Link payment method options (Link is also known as Onelink in the UK).
type CheckoutSessionPaymentMethodOptionsLinkParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Mobilepay payment method options.
type CheckoutSessionPaymentMethodOptionsMobilepayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Multibanco payment method options.
type CheckoutSessionPaymentMethodOptionsMultibancoParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Naver Pay payment method options.
type CheckoutSessionPaymentMethodOptionsNaverPayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the OXXO payment method options.
type CheckoutSessionPaymentMethodOptionsOXXOParams struct {
	// The number of calendar days before an OXXO voucher expires. For example, if you create an OXXO voucher on Monday and you set expires_after_days to 2, the OXXO invoice will expire on Wednesday at 23:59 America/Mexico_City time.
	ExpiresAfterDays *int64 `form:"expires_after_days" json:"expires_after_days,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the P24 payment method options.
type CheckoutSessionPaymentMethodOptionsP24Params struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Confirm that the payer has accepted the P24 terms and conditions.
	TOSShownAndAccepted *bool `form:"tos_shown_and_accepted" json:"tos_shown_and_accepted,omitempty"`
}

// contains details about the Pay By Bank payment method options.
type CheckoutSessionPaymentMethodOptionsPayByBankParams struct{}

// contains details about the PAYCO payment method options.
type CheckoutSessionPaymentMethodOptionsPaycoParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the PayNow payment method options.
type CheckoutSessionPaymentMethodOptionsPayNowParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the PayPal payment method options.
type CheckoutSessionPaymentMethodOptionsPaypalParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// [Preferred locale](https://docs.stripe.com/payments/paypal/supported-locales) of the PayPal checkout page that the customer is redirected to.
	PreferredLocale *string `form:"preferred_locale" json:"preferred_locale,omitempty"`
	// A reference of the PayPal transaction visible to customer which is mapped to PayPal's invoice ID. This must be a globally unique ID if you have configured in your PayPal settings to block multiple payments per invoice ID.
	Reference *string `form:"reference" json:"reference,omitempty"`
	// A reference of the PayPal transaction visible to customer which is mapped to PayPal's invoice ID. This must be a globally unique ID if you have configured in your PayPal settings to block multiple payments per invoice ID.
	ReferenceID *string `form:"reference_id" json:"reference_id,omitempty"`
	// The risk correlation ID for an on-session payment using a saved PayPal payment method.
	RiskCorrelationID *string `form:"risk_correlation_id" json:"risk_correlation_id,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// The Stripe connected account IDs of the sellers on the platform for this transaction (optional). Only allowed when [separate charges and transfers](https://stripe.com/docs/connect/separate-charges-and-transfers) are used.
	Subsellers  []*string                                                   `form:"subsellers" json:"subsellers,omitempty"`
	UnsetFields []CheckoutSessionPaymentMethodOptionsPaypalParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionPaymentMethodOptionsPaypalParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionPaymentMethodOptionsPaypalParams.
type CheckoutSessionPaymentMethodOptionsPaypalParamsUnsetField string

const (
	CheckoutSessionPaymentMethodOptionsPaypalParamsUnsetFieldCaptureMethod    CheckoutSessionPaymentMethodOptionsPaypalParamsUnsetField = "capture_method"
	CheckoutSessionPaymentMethodOptionsPaypalParamsUnsetFieldSetupFutureUsage CheckoutSessionPaymentMethodOptionsPaypalParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionPaymentMethodOptionsPaypalParams) AddUnsetField(field CheckoutSessionPaymentMethodOptionsPaypalParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// contains details about the PayPay payment method options.
type CheckoutSessionPaymentMethodOptionsPaypayParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// The merchant's subscription identifier for this off-session charge.
	SubscriptionReference *string `form:"subscription_reference" json:"subscription_reference,omitempty"`
}

// Additional fields for Mandate creation
type CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParams struct {
	// Amount that will be collected. It is required when `amount_type` is `fixed`.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// The type of amount that will be collected. The amount charged must be exact or up to the value of `amount` param for `fixed` or `maximum` type respectively. Defaults to `maximum`.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// Date, in YYYY-MM-DD format, after which payments will not be collected. Defaults to no end date.
	EndDate *string `form:"end_date" json:"end_date,omitempty"`
	// The periodicity at which payments will be collected. Defaults to `adhoc`.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// The number of payments that will be made during a payment period. Defaults to 1 except for when `payment_schedule` is `adhoc`. In that case, it defaults to no limit.
	PaymentsPerPeriod *int64 `form:"payments_per_period" json:"payments_per_period,omitempty"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose *string `form:"purpose" json:"purpose,omitempty"`
	// Date, in YYYY-MM-DD format, from which payments will be collected. Defaults to confirmation time.
	StartDate   *string                                                                  `form:"start_date" json:"start_date,omitempty"`
	UnsetFields []CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParams.
type CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField string

const (
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldAmount            CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "amount"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldAmountType        CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "amount_type"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldEndDate           CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "end_date"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldPaymentSchedule   CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "payment_schedule"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldPaymentsPerPeriod CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "payments_per_period"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldPurpose           CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "purpose"
	CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldStartDate         CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "start_date"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParams) AddUnsetField(field CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// contains details about the PayTo payment method options.
type CheckoutSessionPaymentMethodOptionsPaytoParams struct {
	// Additional fields for Mandate creation
	MandateOptions *CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Additional fields for mandate creation.
type CheckoutSessionPaymentMethodOptionsPixMandateOptionsParams struct {
	// Amount to be charged for future payments. Required when `amount_type=fixed`. If not provided for `amount_type=maximum`, defaults to 40000.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// Determines if the amount includes the IOF tax. Defaults to `never`.
	AmountIncludesIof *string `form:"amount_includes_iof" json:"amount_includes_iof,omitempty"`
	// Type of amount. Defaults to `maximum`.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Only `brl` is supported currently.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Date when the mandate expires and no further payments will be charged, in `YYYY-MM-DD`. If not provided, the mandate will be active until canceled. If provided, end date should be after start date.
	EndDate *string `form:"end_date" json:"end_date,omitempty"`
	// Schedule at which the future payments will be charged. Defaults to `monthly`.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// Subscription name displayed to buyers in their bank app. Defaults to the displayable business name.
	Reference *string `form:"reference" json:"reference,omitempty"`
	// Start date of the mandate, in `YYYY-MM-DD`. Start date should be at least 3 days in the future. Defaults to 3 days after the current date.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// contains details about the Pix payment method options.
type CheckoutSessionPaymentMethodOptionsPixParams struct {
	// Determines if the amount includes the IOF tax. Defaults to `never`.
	AmountIncludesIof *string `form:"amount_includes_iof" json:"amount_includes_iof,omitempty"`
	// The number of seconds after PaymentIntent confirmation when the Pix expires (between 60 and 1209600, inclusive). If unspecified, defaults to 14400 seconds (4 hours).
	ExpiresAfterSeconds *int64 `form:"expires_after_seconds" json:"expires_after_seconds,omitempty"`
	// Additional fields for mandate creation.
	MandateOptions *CheckoutSessionPaymentMethodOptionsPixMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the RevolutPay payment method options.
type CheckoutSessionPaymentMethodOptionsRevolutPayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Samsung Pay payment method options.
type CheckoutSessionPaymentMethodOptionsSamsungPayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Satispay payment method options.
type CheckoutSessionPaymentMethodOptionsSatispayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
}

// contains details about the Scalapay payment method options.
type CheckoutSessionPaymentMethodOptionsScalapayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
}

// Additional fields for Mandate creation
type CheckoutSessionPaymentMethodOptionsSEPADebitMandateOptionsParams struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'STRIPE'.
	ReferencePrefix *string                                                                      `form:"reference_prefix" json:"reference_prefix,omitempty"`
	UnsetFields     []CheckoutSessionPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionPaymentMethodOptionsSEPADebitMandateOptionsParams.
type CheckoutSessionPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField string

const (
	CheckoutSessionPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetFieldReferencePrefix CheckoutSessionPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField = "reference_prefix"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionPaymentMethodOptionsSEPADebitMandateOptionsParams) AddUnsetField(field CheckoutSessionPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// contains details about the Sepa Debit payment method options.
type CheckoutSessionPaymentMethodOptionsSEPADebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *CheckoutSessionPaymentMethodOptionsSEPADebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate *string `form:"target_date" json:"target_date,omitempty"`
}

// contains details about the SeQura payment method options.
type CheckoutSessionPaymentMethodOptionsSequraParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
}

// contains details about the Sofort payment method options.
type CheckoutSessionPaymentMethodOptionsSofortParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Stripe Balance payment method options.
type CheckoutSessionPaymentMethodOptionsStripeBalanceParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Sunbit payment method options.
type CheckoutSessionPaymentMethodOptionsSunbitParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Swish payment method options.
type CheckoutSessionPaymentMethodOptionsSwishParams struct {
	// The order reference that will be displayed to customers in the Swish application. Defaults to the `id` of the Payment Intent.
	Reference *string `form:"reference" json:"reference,omitempty"`
}

// contains details about the TWINT payment method options.
type CheckoutSessionPaymentMethodOptionsTWINTParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Additional fields for Mandate creation
type CheckoutSessionPaymentMethodOptionsUpiMandateOptionsParams struct {
	// Amount to be charged for future payments.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
}

// contains details about the UPI payment method options.
type CheckoutSessionPaymentMethodOptionsUpiParams struct {
	// Additional fields for Mandate creation
	MandateOptions   *CheckoutSessionPaymentMethodOptionsUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	SetupFutureUsage *string                                                     `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []CheckoutSessionPaymentMethodOptionsUpiParamsUnsetField    `form:"-" json:"-"`
}

// CheckoutSessionPaymentMethodOptionsUpiParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionPaymentMethodOptionsUpiParams.
type CheckoutSessionPaymentMethodOptionsUpiParamsUnsetField string

const (
	CheckoutSessionPaymentMethodOptionsUpiParamsUnsetFieldSetupFutureUsage CheckoutSessionPaymentMethodOptionsUpiParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionPaymentMethodOptionsUpiParams) AddUnsetField(field CheckoutSessionPaymentMethodOptionsUpiParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Additional fields for Financial Connections Session creation
type CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsParams struct {
	// The list of permissions to request. If this parameter is passed, the `payment_method` permission must be included. Valid permissions include: `balances`, `ownership`, `payment_method`, and `transactions`.
	Permissions []*string `form:"permissions" json:"permissions,omitempty"`
	// List of data features that you would like to retrieve upon account creation.
	Prefetch []*string `form:"prefetch" json:"prefetch,omitempty"`
}

// contains details about the Us Bank Account payment method options.
type CheckoutSessionPaymentMethodOptionsUSBankAccountParams struct {
	// Additional fields for Financial Connections Session creation
	FinancialConnections *CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsParams `form:"financial_connections" json:"financial_connections,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate *string `form:"target_date" json:"target_date,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// contains details about the WeChat Pay payment method options.
type CheckoutSessionPaymentMethodOptionsWeChatPayParams struct {
	// The app ID registered with WeChat Pay. Only required when client is ios or android.
	AppID *string `form:"app_id" json:"app_id,omitempty"`
	// The client type that the end customer will pay from
	Client *string `form:"client" json:"client"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Payment-method-specific configuration.
type CheckoutSessionPaymentMethodOptionsParams struct {
	// contains details about the ACSS Debit payment method options. You can't set this parameter if `ui_mode` is `elements`.
	ACSSDebit *CheckoutSessionPaymentMethodOptionsACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// contains details about the Affirm payment method options.
	Affirm *CheckoutSessionPaymentMethodOptionsAffirmParams `form:"affirm" json:"affirm,omitempty"`
	// contains details about the Afterpay Clearpay payment method options.
	AfterpayClearpay *CheckoutSessionPaymentMethodOptionsAfterpayClearpayParams `form:"afterpay_clearpay" json:"afterpay_clearpay,omitempty"`
	// contains details about the Alipay payment method options.
	Alipay *CheckoutSessionPaymentMethodOptionsAlipayParams `form:"alipay" json:"alipay,omitempty"`
	// contains details about the Alma payment method options.
	Alma *CheckoutSessionPaymentMethodOptionsAlmaParams `form:"alma" json:"alma,omitempty"`
	// contains details about the AmazonPay payment method options.
	AmazonPay *CheckoutSessionPaymentMethodOptionsAmazonPayParams `form:"amazon_pay" json:"amazon_pay,omitempty"`
	// contains details about the AU Becs Debit payment method options.
	AUBECSDebit *CheckoutSessionPaymentMethodOptionsAUBECSDebitParams `form:"au_becs_debit" json:"au_becs_debit,omitempty"`
	// contains details about the Bacs Debit payment method options.
	BACSDebit *CheckoutSessionPaymentMethodOptionsBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// contains details about the Bancontact payment method options.
	Bancontact *CheckoutSessionPaymentMethodOptionsBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// contains details about the Billie payment method options.
	Billie *CheckoutSessionPaymentMethodOptionsBillieParams `form:"billie" json:"billie,omitempty"`
	// contains details about the Bizum payment method options.
	Bizum *CheckoutSessionPaymentMethodOptionsBizumParams `form:"bizum" json:"bizum,omitempty"`
	// contains details about the BLIK payment method options.
	BLIK *CheckoutSessionPaymentMethodOptionsBLIKParams `form:"blik" json:"blik,omitempty"`
	// contains details about the Boleto payment method options.
	Boleto *CheckoutSessionPaymentMethodOptionsBoletoParams `form:"boleto" json:"boleto,omitempty"`
	// contains details about the Card payment method options.
	Card *CheckoutSessionPaymentMethodOptionsCardParams `form:"card" json:"card,omitempty"`
	// contains details about the Cashapp Pay payment method options.
	CashApp *CheckoutSessionPaymentMethodOptionsCashAppParams `form:"cashapp" json:"cashapp,omitempty"`
	// contains details about the Crypto payment method options.
	Crypto *CheckoutSessionPaymentMethodOptionsCryptoParams `form:"crypto" json:"crypto,omitempty"`
	// contains details about the Customer Balance payment method options.
	CustomerBalance *CheckoutSessionPaymentMethodOptionsCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// contains details about the DemoPay payment method options.
	DemoPay *CheckoutSessionPaymentMethodOptionsDemoPayParams `form:"demo_pay" json:"demo_pay,omitempty"`
	// contains details about the EPS payment method options.
	EPS *CheckoutSessionPaymentMethodOptionsEPSParams `form:"eps" json:"eps,omitempty"`
	// contains details about the FPX payment method options.
	FPX *CheckoutSessionPaymentMethodOptionsFPXParams `form:"fpx" json:"fpx,omitempty"`
	// contains details about the Giropay payment method options.
	Giropay *CheckoutSessionPaymentMethodOptionsGiropayParams `form:"giropay" json:"giropay,omitempty"`
	// contains details about the Grabpay payment method options.
	Grabpay *CheckoutSessionPaymentMethodOptionsGrabpayParams `form:"grabpay" json:"grabpay,omitempty"`
	// contains details about the Ideal payment method options.
	IDEAL *CheckoutSessionPaymentMethodOptionsIDEALParams `form:"ideal" json:"ideal,omitempty"`
	// contains details about the Kakao Pay payment method options.
	KakaoPay *CheckoutSessionPaymentMethodOptionsKakaoPayParams `form:"kakao_pay" json:"kakao_pay,omitempty"`
	// contains details about the Klarna payment method options.
	Klarna *CheckoutSessionPaymentMethodOptionsKlarnaParams `form:"klarna" json:"klarna,omitempty"`
	// contains details about the Konbini payment method options.
	Konbini *CheckoutSessionPaymentMethodOptionsKonbiniParams `form:"konbini" json:"konbini,omitempty"`
	// contains details about the Korean card payment method options.
	KrCard *CheckoutSessionPaymentMethodOptionsKrCardParams `form:"kr_card" json:"kr_card,omitempty"`
	// contains details about the Link payment method options (Link is also known as Onelink in the UK).
	Link *CheckoutSessionPaymentMethodOptionsLinkParams `form:"link" json:"link,omitempty"`
	// contains details about the Mobilepay payment method options.
	Mobilepay *CheckoutSessionPaymentMethodOptionsMobilepayParams `form:"mobilepay" json:"mobilepay,omitempty"`
	// contains details about the Multibanco payment method options.
	Multibanco *CheckoutSessionPaymentMethodOptionsMultibancoParams `form:"multibanco" json:"multibanco,omitempty"`
	// contains details about the Naver Pay payment method options.
	NaverPay *CheckoutSessionPaymentMethodOptionsNaverPayParams `form:"naver_pay" json:"naver_pay,omitempty"`
	// contains details about the OXXO payment method options.
	OXXO *CheckoutSessionPaymentMethodOptionsOXXOParams `form:"oxxo" json:"oxxo,omitempty"`
	// contains details about the P24 payment method options.
	P24 *CheckoutSessionPaymentMethodOptionsP24Params `form:"p24" json:"p24,omitempty"`
	// contains details about the Pay By Bank payment method options.
	PayByBank *CheckoutSessionPaymentMethodOptionsPayByBankParams `form:"pay_by_bank" json:"pay_by_bank,omitempty"`
	// contains details about the PAYCO payment method options.
	Payco *CheckoutSessionPaymentMethodOptionsPaycoParams `form:"payco" json:"payco,omitempty"`
	// contains details about the PayNow payment method options.
	PayNow *CheckoutSessionPaymentMethodOptionsPayNowParams `form:"paynow" json:"paynow,omitempty"`
	// contains details about the PayPal payment method options.
	Paypal *CheckoutSessionPaymentMethodOptionsPaypalParams `form:"paypal" json:"paypal,omitempty"`
	// contains details about the PayPay payment method options.
	Paypay *CheckoutSessionPaymentMethodOptionsPaypayParams `form:"paypay" json:"paypay,omitempty"`
	// contains details about the PayTo payment method options.
	Payto *CheckoutSessionPaymentMethodOptionsPaytoParams `form:"payto" json:"payto,omitempty"`
	// contains details about the Pix payment method options.
	Pix *CheckoutSessionPaymentMethodOptionsPixParams `form:"pix" json:"pix,omitempty"`
	// contains details about the RevolutPay payment method options.
	RevolutPay *CheckoutSessionPaymentMethodOptionsRevolutPayParams `form:"revolut_pay" json:"revolut_pay,omitempty"`
	// contains details about the Samsung Pay payment method options.
	SamsungPay *CheckoutSessionPaymentMethodOptionsSamsungPayParams `form:"samsung_pay" json:"samsung_pay,omitempty"`
	// contains details about the Satispay payment method options.
	Satispay *CheckoutSessionPaymentMethodOptionsSatispayParams `form:"satispay" json:"satispay,omitempty"`
	// contains details about the Scalapay payment method options.
	Scalapay *CheckoutSessionPaymentMethodOptionsScalapayParams `form:"scalapay" json:"scalapay,omitempty"`
	// contains details about the Sepa Debit payment method options.
	SEPADebit *CheckoutSessionPaymentMethodOptionsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// contains details about the SeQura payment method options.
	Sequra *CheckoutSessionPaymentMethodOptionsSequraParams `form:"sequra" json:"sequra,omitempty"`
	// contains details about the Sofort payment method options.
	Sofort *CheckoutSessionPaymentMethodOptionsSofortParams `form:"sofort" json:"sofort,omitempty"`
	// contains details about the Stripe Balance payment method options.
	StripeBalance *CheckoutSessionPaymentMethodOptionsStripeBalanceParams `form:"stripe_balance" json:"stripe_balance,omitempty"`
	// contains details about the Sunbit payment method options.
	Sunbit *CheckoutSessionPaymentMethodOptionsSunbitParams `form:"sunbit" json:"sunbit,omitempty"`
	// contains details about the Swish payment method options.
	Swish *CheckoutSessionPaymentMethodOptionsSwishParams `form:"swish" json:"swish,omitempty"`
	// contains details about the TWINT payment method options.
	TWINT *CheckoutSessionPaymentMethodOptionsTWINTParams `form:"twint" json:"twint,omitempty"`
	// contains details about the UPI payment method options.
	Upi *CheckoutSessionPaymentMethodOptionsUpiParams `form:"upi" json:"upi,omitempty"`
	// contains details about the Us Bank Account payment method options.
	USBankAccount *CheckoutSessionPaymentMethodOptionsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// contains details about the WeChat Pay payment method options.
	WeChatPay *CheckoutSessionPaymentMethodOptionsWeChatPayParams `form:"wechat_pay" json:"wechat_pay,omitempty"`
}

// Configures an application fee transferred to the application owner's Stripe account.
type CheckoutSessionPaymentSettingsApplicationFeeDataParams struct {
	// The amount of the application fee, in the currency's smallest unit, to apply to the initial payment and transfer to the application owner's Stripe account. The application fee is capped at the total amount captured.
	InitialAmount *int64 `form:"initial_amount" json:"initial_amount,omitempty"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of each payment total that will be transferred to the application owner's Stripe account.
	PercentageDecimal *decimal.Decimal `form:"percentage_decimal" json:"percentage_decimal,omitempty"`
}

// Configures how much of each payment is transferred to the destination account. If omitted, the entire amount is transferred.
type CheckoutSessionPaymentSettingsTransferDataTransferAmountParams struct {
	// The amount, in the currency's smallest unit, that will be transferred to the destination account when the initial payment succeeds.
	InitialAmount *int64 `form:"initial_amount" json:"initial_amount,omitempty"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of each payment total that will be transferred to the destination account.
	PercentageDecimal *decimal.Decimal `form:"percentage_decimal" json:"percentage_decimal,omitempty"`
}

// Configures automatic transfers to a connected account when payments succeed.
type CheckoutSessionPaymentSettingsTransferDataParams struct {
	// If specified, successful charges will be attributed to the destination
	// account for tax reporting, and the funds from charges will be transferred
	// to the destination account. The ID of the resulting transfer will be
	// returned on the successful charge's `transfer` field.
	Destination *string `form:"destination" json:"destination"`
	// Configures how much of each payment is transferred to the destination account. If omitted, the entire amount is transferred.
	TransferAmount *CheckoutSessionPaymentSettingsTransferDataTransferAmountParams `form:"transfer_amount" json:"transfer_amount,omitempty"`
}

// A subset of parameters to configure the payment for this Checkout Session.
type CheckoutSessionPaymentSettingsParams struct {
	// Configures an application fee transferred to the application owner's Stripe account.
	ApplicationFeeData *CheckoutSessionPaymentSettingsApplicationFeeDataParams `form:"application_fee_data" json:"application_fee_data,omitempty"`
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Indicates that you intend to [make future payments](https://docs.stripe.com/payments/payment-intents#future-usage) with the payment
	// method collected by this Checkout Session.
	//
	// When setting this to `on_session`, Checkout will show a notice to the
	// customer that their payment details will be saved.
	//
	// When setting this to `off_session`, Checkout will show a notice to the
	// customer that their payment details will be saved and used for future
	// payments.
	//
	// If a Customer has been provided or Checkout creates a new Customer,
	// Checkout will attach the payment method to the Customer.
	//
	// If Checkout does not create a Customer, the payment method is not attached
	// to a Customer. To reuse the payment method, you can retrieve it from the
	// Checkout Session's PaymentIntent.
	//
	// When processing card payments, Checkout also uses `setup_future_usage`
	// to dynamically optimize your payment flow and comply with regional
	// legislation and network rules, such as SCA.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Text that appears on the customer's statement as the statement descriptor for a non-card charge. This value overrides the account's default statement descriptor. For information about requirements, including the 22-character limit, see [the Statement Descriptor docs](https://docs.stripe.com/get-started/account/statement-descriptors).
	//
	// Setting this value for a card charge returns an error. For card charges, set the [statement_descriptor_suffix](https://docs.stripe.com/get-started/account/statement-descriptors#dynamic) instead.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// Configures automatic transfers to a connected account when payments succeed.
	TransferData *CheckoutSessionPaymentSettingsTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	// A string that identifies the initial payment as part of a group.
	TransferGroup *string `form:"transfer_group" json:"transfer_group,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionPaymentSettingsParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Permissions for updating the Checkout Session.
type CheckoutSessionPermissionsUpdateParams struct {
	// Determines which entity is allowed to update the line items.
	//
	// Default is `client_only`. Stripe Checkout client will automatically update the line items. If set to `server_only`, only your server is allowed to update the line items.
	//
	// When set to `server_only`, you must add the onLineItemsChange event handler when initializing the Stripe Checkout client and manually update the line items from your server using the Stripe API.
	LineItems *string `form:"line_items" json:"line_items,omitempty"`
	// Determines which entity is allowed to update the shipping details.
	//
	// Default is `client_only`. Stripe Checkout client will automatically update the shipping details. If set to `server_only`, only your server is allowed to update the shipping details.
	//
	// This parameter is only supported when `ui_mode=elements`.
	ShippingDetails *string `form:"shipping_details" json:"shipping_details,omitempty"`
}

// This property is used to set up permissions for various actions (for example, update) on the CheckoutSession object. Can only be set when creating `embedded_page` or `elements` sessions.
//
// For specific permissions, please refer to their dedicated subsections, such as `permissions.update_shipping_details`.
type CheckoutSessionPermissionsParams struct {
	// Permissions for updating the Checkout Session.
	Update *CheckoutSessionPermissionsUpdateParams `form:"update" json:"update,omitempty"`
	// Determines which entity is allowed to update the discounts (coupons or promotion codes) that apply to this session.
	//
	// Default is `client_only`. Stripe Checkout client will automatically handle discount updates. If set to `server_only`, only your server is allowed to update discounts.
	UpdateDiscounts *string `form:"update_discounts" json:"update_discounts,omitempty"`
	// Determines which entity is allowed to update the line items.
	//
	// Default is `client_only`. Stripe Checkout client will automatically update the line items. If set to `server_only`, only your server is allowed to update the line items.
	//
	// When set to `server_only`, you must add the onLineItemsChange event handler when initializing the Stripe Checkout client and manually update the line items from your server using the Stripe API.
	UpdateLineItems *string `form:"update_line_items" json:"update_line_items,omitempty"`
	// Determines which entity is allowed to update the shipping details.
	//
	// Default is `client_only`. Stripe Checkout client will automatically update the shipping details. If set to `server_only`, only your server is allowed to update the shipping details.
	//
	// This parameter is only supported when `ui_mode=elements`.
	UpdateShippingDetails *string `form:"update_shipping_details" json:"update_shipping_details,omitempty"`
}

// Controls phone number collection settings for the session.
//
// We recommend that you review your privacy policy and check with your legal contacts
// before using this feature. Learn more about [collecting phone numbers with Checkout](https://docs.stripe.com/payments/checkout/phone-numbers).
type CheckoutSessionPhoneNumberCollectionParams struct {
	// Set to `true` to enable phone number collection.
	//
	// Can only be set in `payment` and `subscription` mode.
	Enabled *bool `form:"enabled" json:"enabled"`
}

// Controls saved payment method settings for the session. Only available in `payment` and `subscription` mode.
type CheckoutSessionSavedPaymentMethodOptionsParams struct {
	// Uses the `allow_redisplay` value of each saved payment method to filter the set presented to a returning customer. By default, only saved payment methods with 'allow_redisplay: ‘always' are shown in Checkout.
	AllowRedisplayFilters []*string `form:"allow_redisplay_filters" json:"allow_redisplay_filters,omitempty"`
	// The ID of a saved payment method to select when the Payment Element renders, for example `pm_1MqLiJLkdIwHu7ixUEgbFdYF`. Takes precedence over the customer's default payment method. If the ID doesn't match one of the payment methods the Element is displaying, the Element selects a payment method as it normally would and no error is returned. Preselecting a payment method never changes which payment methods the Element displays, and never modifies the payment method, the customer, or this session. The preselection is fixed once set. To preselect a different payment method, create a new session. An Element that's already on the page keeps its current selection.
	PaymentMethodPreselect *string `form:"payment_method_preselect" json:"payment_method_preselect,omitempty"`
	// Enable customers to choose if they wish to remove their saved payment methods. Disabled by default.
	PaymentMethodRemove *string `form:"payment_method_remove" json:"payment_method_remove,omitempty"`
	// Enable customers to choose if they wish to save their payment method for future use. Disabled by default.
	PaymentMethodSave *string `form:"payment_method_save" json:"payment_method_save,omitempty"`
}

// A subset of parameters to be passed to SetupIntent creation for Checkout Sessions in `setup` mode.
type CheckoutSessionSetupIntentDataParams struct {
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The Stripe account for which the setup is intended.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionSetupIntentDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// When set, provides configuration for Checkout to collect a shipping address from a customer.
type CheckoutSessionShippingAddressCollectionParams struct {
	// An array of two-letter ISO country codes representing which countries Checkout should provide as options for
	// shipping locations.
	AllowedCountries []*string `form:"allowed_countries" json:"allowed_countries"`
}

// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
type CheckoutSessionShippingOptionShippingRateDataDeliveryEstimateMaximumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The lower bound of the estimated range. If empty, represents no lower bound.
type CheckoutSessionShippingOptionShippingRateDataDeliveryEstimateMinimumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
type CheckoutSessionShippingOptionShippingRateDataDeliveryEstimateParams struct {
	// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
	Maximum *CheckoutSessionShippingOptionShippingRateDataDeliveryEstimateMaximumParams `form:"maximum" json:"maximum,omitempty"`
	// The lower bound of the estimated range. If empty, represents no lower bound.
	Minimum *CheckoutSessionShippingOptionShippingRateDataDeliveryEstimateMinimumParams `form:"minimum" json:"minimum,omitempty"`
}

// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
type CheckoutSessionShippingOptionShippingRateDataFixedAmountCurrencyOptionsParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Specifies whether the rate is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
}

// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
type CheckoutSessionShippingOptionShippingRateDataFixedAmountParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
	CurrencyOptions map[string]*CheckoutSessionShippingOptionShippingRateDataFixedAmountCurrencyOptionsParams `form:"currency_options" json:"currency_options,omitempty"`
}

// Parameters to be passed to Shipping Rate creation for this shipping option.
type CheckoutSessionShippingOptionShippingRateDataParams struct {
	// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DeliveryEstimate *CheckoutSessionShippingOptionShippingRateDataDeliveryEstimateParams `form:"delivery_estimate" json:"delivery_estimate,omitempty"`
	// The name of the shipping rate, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DisplayName *string `form:"display_name" json:"display_name"`
	// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
	FixedAmount *CheckoutSessionShippingOptionShippingRateDataFixedAmountParams `form:"fixed_amount" json:"fixed_amount,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Specifies whether the rate is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID. The Shipping tax code is `txcd_92010001`.
	TaxCode *string `form:"tax_code" json:"tax_code,omitempty"`
	// The type of calculation to use on the shipping rate.
	Type *string `form:"type" json:"type,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionShippingOptionShippingRateDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The shipping rate options to apply to this Session. Up to a maximum of 5.
type CheckoutSessionShippingOptionParams struct {
	// The ID of the Shipping Rate to use for this shipping option.
	ShippingRate *string `form:"shipping_rate" json:"shipping_rate,omitempty"`
	// Parameters to be passed to Shipping Rate creation for this shipping option.
	ShippingRateData *CheckoutSessionShippingOptionShippingRateDataParams `form:"shipping_rate_data" json:"shipping_rate_data,omitempty"`
	// The tax rates that will be applied to this shipping option. This parameter is only supported for Checkout Sessions with `ui_mode` set to `form` or `elements`.
	TaxRates    []*string                                       `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []CheckoutSessionShippingOptionParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionShippingOptionParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionShippingOptionParams.
type CheckoutSessionShippingOptionParamsUnsetField string

const (
	CheckoutSessionShippingOptionParamsUnsetFieldTaxRates CheckoutSessionShippingOptionParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionShippingOptionParams) AddUnsetField(field CheckoutSessionShippingOptionParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Configures when the subscription schedule's billing cycle anchors to a specific day of the week or month.
type CheckoutSessionSubscriptionDataBillingCycleAnchorConfigParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configure behavior for flexible billing mode.
type CheckoutSessionSubscriptionDataBillingModeFlexibleParams struct {
	// Controls how invoices and invoice items display proration amounts and discount amounts.
	ProrationDiscounts *string `form:"proration_discounts" json:"proration_discounts,omitempty"`
}

// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
type CheckoutSessionSubscriptionDataBillingModeParams struct {
	// Configure behavior for flexible billing mode.
	Flexible *CheckoutSessionSubscriptionDataBillingModeFlexibleParams `form:"flexible" json:"flexible,omitempty"`
	// Controls the calculation and orchestration of prorations and invoices for subscriptions. If no value is passed, the default is `flexible`.
	Type *string `form:"type" json:"type"`
}

// A list of up to 4 custom fields to be displayed on the invoice.
type CheckoutSessionSubscriptionDataInvoiceSettingsCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type CheckoutSessionSubscriptionDataInvoiceSettingsIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// All invoices will be billed using the specified settings.
type CheckoutSessionSubscriptionDataInvoiceSettingsParams struct {
	// The account tax IDs associated with the subscription. Will be set on invoices generated by the subscription.
	AccountTaxIDs []*string `form:"account_tax_ids" json:"account_tax_ids,omitempty"`
	// A list of up to 4 custom fields to be displayed on the invoice.
	CustomFields []*CheckoutSessionSubscriptionDataInvoiceSettingsCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Footer to be displayed on the invoice.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer      *CheckoutSessionSubscriptionDataInvoiceSettingsIssuerParams      `form:"issuer" json:"issuer,omitempty"`
	UnsetFields []CheckoutSessionSubscriptionDataInvoiceSettingsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionSubscriptionDataInvoiceSettingsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionSubscriptionDataInvoiceSettingsParams.
type CheckoutSessionSubscriptionDataInvoiceSettingsParamsUnsetField string

const (
	CheckoutSessionSubscriptionDataInvoiceSettingsParamsUnsetFieldAccountTaxIDs CheckoutSessionSubscriptionDataInvoiceSettingsParamsUnsetField = "account_tax_ids"
	CheckoutSessionSubscriptionDataInvoiceSettingsParamsUnsetFieldCustomFields  CheckoutSessionSubscriptionDataInvoiceSettingsParamsUnsetField = "custom_fields"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionSubscriptionDataInvoiceSettingsParams) AddUnsetField(field CheckoutSessionSubscriptionDataInvoiceSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Specifies an interval for how often to bill for any pending invoice items. It is analogous to calling [Create an invoice](https://docs.stripe.com/api#create_invoice) for the given subscription at the specified interval.
type CheckoutSessionSubscriptionDataPendingInvoiceItemIntervalParams struct {
	// Specifies invoicing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between invoices. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// If specified, the funds from the subscription's invoices will be transferred to the destination and the ID of the resulting transfers will be found on the resulting charges.
type CheckoutSessionSubscriptionDataTransferDataParams struct {
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the destination account. By default, the entire amount is transferred to the destination.
	AmountPercent *float64 `form:"amount_percent" json:"amount_percent,omitempty"`
	// ID of an existing, connected Stripe account.
	Destination *string `form:"destination" json:"destination"`
}

// Defines how the subscription should behave when the user's free trial ends.
type CheckoutSessionSubscriptionDataTrialSettingsEndBehaviorParams struct {
	// Indicates how the subscription's billing cycle anchor is reset when a trial ends. Defaults to `now`.
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Indicates how the subscription should change when the trial ends if the user did not provide a payment method.
	MissingPaymentMethod *string `form:"missing_payment_method" json:"missing_payment_method"`
}

// Settings related to subscription trials.
type CheckoutSessionSubscriptionDataTrialSettingsParams struct {
	// Defines how the subscription should behave when the user's free trial ends.
	EndBehavior *CheckoutSessionSubscriptionDataTrialSettingsEndBehaviorParams `form:"end_behavior" json:"end_behavior"`
}

// A subset of parameters to be passed to subscription creation for Checkout Sessions in `subscription` mode.
type CheckoutSessionSubscriptionDataParams struct {
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the application owner's Stripe account. To use an application fee percent, the checkout session must be made on behalf of another account, using the `Stripe-Account` header or an OAuth key, or have `subscription_data.transfer_data.destination` set. For more information, see the application fees [documentation](https://docs.stripe.com/connect/subscriptions#collect-fees).
	ApplicationFeePercent *float64 `form:"application_fee_percent" json:"application_fee_percent,omitempty"`
	// A future timestamp to anchor the subscription's billing cycle for new subscriptions.
	BillingCycleAnchor *int64 `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Configures when the subscription schedule's billing cycle anchors to a specific day of the week or month.
	BillingCycleAnchorConfig *CheckoutSessionSubscriptionDataBillingCycleAnchorConfigParams `form:"billing_cycle_anchor_config" json:"billing_cycle_anchor_config,omitempty"`
	// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
	BillingMode *CheckoutSessionSubscriptionDataBillingModeParams `form:"billing_mode" json:"billing_mode,omitempty"`
	// The tax rates that will apply to any subscription item that does not have
	// `tax_rates` set. Invoices created will have their `default_tax_rates` populated
	// from the subscription.
	DefaultTaxRates []*string `form:"default_tax_rates" json:"default_tax_rates,omitempty"`
	// The subscription's description, meant to be displayable to the customer.
	// Use this field to optionally store an explanation of the subscription
	// for rendering in the [customer portal](https://docs.stripe.com/customer-management).
	Description *string `form:"description" json:"description,omitempty"`
	// All invoices will be billed using the specified settings.
	InvoiceSettings *CheckoutSessionSubscriptionDataInvoiceSettingsParams `form:"invoice_settings" json:"invoice_settings,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The account on behalf of which to charge, for each of the subscription's invoices.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// Specifies an interval for how often to bill for any pending invoice items. It is analogous to calling [Create an invoice](https://docs.stripe.com/api#create_invoice) for the given subscription at the specified interval.
	PendingInvoiceItemInterval *CheckoutSessionSubscriptionDataPendingInvoiceItemIntervalParams `form:"pending_invoice_item_interval" json:"pending_invoice_item_interval,omitempty"`
	// Determines how to handle prorations resulting from the `billing_cycle_anchor`. If no value is passed, the default is `create_prorations`.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// If specified, the funds from the subscription's invoices will be transferred to the destination and the ID of the resulting transfers will be found on the resulting charges.
	TransferData *CheckoutSessionSubscriptionDataTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	// Unix timestamp representing the end of the trial period the customer will get before being charged for the first time. Has to be at least 48 hours in the future.
	TrialEnd *int64 `form:"trial_end" json:"trial_end,omitempty"`
	// Integer representing the number of trial period days before the customer is charged for the first time. Has to be at least 1.
	TrialPeriodDays *int64 `form:"trial_period_days" json:"trial_period_days,omitempty"`
	// Settings related to subscription trials.
	TrialSettings *CheckoutSessionSubscriptionDataTrialSettingsParams `form:"trial_settings" json:"trial_settings,omitempty"`
	UnsetFields   []CheckoutSessionSubscriptionDataParamsUnsetField   `form:"-" json:"-"`
}

// CheckoutSessionSubscriptionDataParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionSubscriptionDataParams.
type CheckoutSessionSubscriptionDataParamsUnsetField string

const (
	CheckoutSessionSubscriptionDataParamsUnsetFieldPendingInvoiceItemInterval CheckoutSessionSubscriptionDataParamsUnsetField = "pending_invoice_item_interval"
	CheckoutSessionSubscriptionDataParamsUnsetFieldTrialPeriodDays            CheckoutSessionSubscriptionDataParamsUnsetField = "trial_period_days"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionSubscriptionDataParams) AddUnsetField(field CheckoutSessionSubscriptionDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionSubscriptionDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Controls tax ID collection during checkout.
type CheckoutSessionTaxIDCollectionParams struct {
	// Enable tax ID collection during checkout. Defaults to `false`.
	Enabled *bool `form:"enabled" json:"enabled"`
	// Describes whether a tax ID is required during checkout. Defaults to `never`. You can't set this parameter if `ui_mode` is `elements`.
	Required *string `form:"required" json:"required,omitempty"`
}

// contains details about the Link wallet options (Link is also known as Onelink in the UK).
type CheckoutSessionWalletOptionsLinkParams struct {
	// Specifies whether Checkout should display Link as a payment option. By default, Checkout will display all the supported wallets that the Checkout Session was created with. This is the `auto` behavior, and it is the default choice.
	Display *string `form:"display" json:"display,omitempty"`
}

// Wallet-specific configuration.
type CheckoutSessionWalletOptionsParams struct {
	// contains details about the Link wallet options (Link is also known as Onelink in the UK).
	Link *CheckoutSessionWalletOptionsLinkParams `form:"link" json:"link,omitempty"`
}
type CheckoutSessionCheckoutItemRateCardSubscriptionItemParams struct {
	Metadata        map[string]string `form:"metadata" json:"metadata,omitempty"`
	RateCard        *string           `form:"rate_card" json:"rate_card"`
	RateCardVersion *string           `form:"rate_card_version" json:"rate_card_version,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCheckoutItemRateCardSubscriptionItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

type CheckoutSessionCheckoutItemPricingPlanSubscriptionItemComponentConfigurationsLicenseFeeComponentParams struct {
	Quantity *int64 `form:"quantity" json:"quantity"`
}
type CheckoutSessionCheckoutItemPricingPlanSubscriptionItemComponentConfigurationsParams struct {
	LicenseFeeComponent *CheckoutSessionCheckoutItemPricingPlanSubscriptionItemComponentConfigurationsLicenseFeeComponentParams `form:"license_fee_component" json:"license_fee_component,omitempty"`
	Type                *string                                                                                                 `form:"type" json:"type"`
}
type CheckoutSessionCheckoutItemPricingPlanSubscriptionItemParams struct {
	ComponentConfigurations map[string]*CheckoutSessionCheckoutItemPricingPlanSubscriptionItemComponentConfigurationsParams `form:"component_configurations" json:"component_configurations,omitempty"`
	Metadata                map[string]string                                                                               `form:"metadata" json:"metadata,omitempty"`
	PricingPlan             *string                                                                                         `form:"pricing_plan" json:"pricing_plan"`
	PricingPlanVersion      *string                                                                                         `form:"pricing_plan_version" json:"pricing_plan_version,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCheckoutItemPricingPlanSubscriptionItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

type CheckoutSessionCheckoutItemParams struct {
	PricingPlanSubscriptionItem *CheckoutSessionCheckoutItemPricingPlanSubscriptionItemParams `form:"pricing_plan_subscription_item" json:"pricing_plan_subscription_item,omitempty"`
	RateCardSubscriptionItem    *CheckoutSessionCheckoutItemRateCardSubscriptionItemParams    `form:"rate_card_subscription_item" json:"rate_card_subscription_item,omitempty"`
	Type                        *string                                                       `form:"type" json:"type"`
}

// Creates a Checkout Session object.
//
// Validate requests on your server and protect your application's Session-creation endpoint with access controls and limits on repeated creation. See [Protect your Session-creation endpoint](https://docs.stripe.com/payments/accept-a-payment?payment-ui=elements&api-integration=checkout#protect-session-creation).
type CheckoutSessionParams struct {
	Params `form:"*"`
	// Settings for price localization with [Adaptive Pricing](https://docs.stripe.com/payments/checkout/adaptive-pricing).
	AdaptivePricing *CheckoutSessionAdaptivePricingParams `form:"adaptive_pricing" json:"adaptive_pricing,omitempty"`
	// Configure actions after a Checkout Session has expired. You can't set this parameter if `ui_mode` is `elements` or `form`.
	AfterExpiration *CheckoutSessionAfterExpirationParams `form:"after_expiration" json:"after_expiration,omitempty"`
	// A list of the types of payment methods (e.g., `card`) this Checkout Session can accept.
	//
	// Unlike `payment_method_types`, this acts as a filter on the dynamically computed set of
	// eligible payment methods rather than an explicit static list. Only payment methods that
	// are both dynamically eligible and present in this list will be offered to the customer.
	AllowedPaymentMethodTypes []*string `form:"allowed_payment_method_types" json:"allowed_payment_method_types,omitempty"`
	// Enables user redeemable promotion codes.
	AllowPromotionCodes *bool `form:"allow_promotion_codes" json:"allow_promotion_codes,omitempty"`
	// Determines whether the customer's attempt to pay must be manually approved.
	//
	// Default is `auto`, when the customer's attempt to pay is approved automatically with no action required on your server.
	//
	// When set to `manual`, you must approve the customer's attempt to pay by calling [approve](https://docs.stripe.com/api/checkout/sessions/approve) from your server.
	ApprovalMethod *string `form:"approval_method" json:"approval_method,omitempty"`
	// Settings for calculating and adding a pass-through fee (a convenience or service fee) to this session.
	AutomaticPassThroughFee *CheckoutSessionAutomaticPassThroughFeeParams `form:"automatic_pass_through_fee" json:"automatic_pass_through_fee,omitempty"`
	// Settings for automatic surcharge calculation for this session.
	AutomaticSurcharge *CheckoutSessionAutomaticSurchargeParams `form:"automatic_surcharge" json:"automatic_surcharge,omitempty"`
	// Settings for automatic tax lookup for this session and resulting payments, invoices, and subscriptions.
	AutomaticTax *CheckoutSessionAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// Specify whether Checkout should collect the customer's billing address. Defaults to `auto`.
	BillingAddressCollection *string `form:"billing_address_collection" json:"billing_address_collection,omitempty"`
	// The branding settings for the Checkout Session. This parameter is not allowed if ui_mode is `elements`.
	BrandingSettings *CheckoutSessionBrandingSettingsParams `form:"branding_settings" json:"branding_settings,omitempty"`
	// If set, Checkout displays a back button and customers will be directed to this URL if they decide to cancel payment and return to your website. This parameter is not allowed if ui_mode is `embedded_page` or `elements`.
	CancelURL     *string                              `form:"cancel_url" json:"cancel_url,omitempty"`
	CheckoutItems []*CheckoutSessionCheckoutItemParams `form:"checkout_items" json:"checkout_items,omitempty"`
	// A unique string to reference the Checkout Session. This can be a
	// customer ID, a cart ID, or similar, and can be used to reconcile the
	// session with your internal systems.
	ClientReferenceID *string `form:"client_reference_id" json:"client_reference_id,omitempty"`
	// Information about the customer collected within the Checkout Session. Can only be set when updating `embedded_page` or `elements` sessions.
	CollectedInformation *CheckoutSessionCollectedInformationParams `form:"collected_information" json:"collected_information,omitempty"`
	// Configure fields for the Checkout Session to gather active consent from customers.
	ConsentCollection *CheckoutSessionConsentCollectionParams `form:"consent_collection" json:"consent_collection,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies). Required in `setup` mode when `allowed_payment_method_types` is not set.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// ID of an existing Customer, if one exists. In `payment` mode, the customer's most recently saved card
	// payment method will be used to prefill the email, name, card details, and billing address
	// on the Checkout page. In `subscription` mode, the customer's [default payment method](https://docs.stripe.com/api/customers/update#update_customer-invoice_settings-default_payment_method)
	// will be used if it's a card, otherwise the most recently saved card will be used. A valid billing address, billing name and billing email are required on the payment method for Checkout to prefill the customer's card details.
	//
	// If the Customer already has a valid [email](https://docs.stripe.com/api/customers/object#customer_object-email) set, the email will be prefilled and not editable in Checkout.
	// If the Customer does not have a valid `email`, Checkout will set the email entered during the session on the Customer.
	//
	// If blank for Checkout Sessions in `subscription` mode or with `customer_creation` set as `always` in `payment` mode, Checkout will create a new Customer object based on information provided during the payment flow.
	//
	// You can set [`payment_intent_data.setup_future_usage`](https://docs.stripe.com/api/checkout/sessions/create#create_checkout_session-payment_intent_data-setup_future_usage) to have Checkout automatically attach the payment method to the Customer you pass in for future reuse.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// ID of an existing Account, if one exists. Has the same behavior as `customer`.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// Configure whether a Checkout Session creates a [Customer](https://docs.stripe.com/api/customers) during Session confirmation.
	//
	// When a Customer is not created, you can still retrieve email, address, and other customer data entered in Checkout
	// with [customer_details](https://docs.stripe.com/api/checkout/sessions/object#checkout_session_object-customer_details).
	//
	// Sessions that don't create Customers instead are grouped by [guest customers](https://docs.stripe.com/payments/checkout/guest-customers)
	// in the Dashboard. Promotion codes limited to first time customers will return invalid for these Sessions.
	//
	// Can only be set in `payment` and `setup` mode.
	CustomerCreation *string `form:"customer_creation" json:"customer_creation,omitempty"`
	// If provided, this value will be used when the Customer object is created.
	// If not provided, customers will be asked to enter their email address.
	// Use this parameter to prefill customer data if you already have an email
	// on file. To access information about the customer once a session is
	// complete, use the `customer` field.
	CustomerEmail *string `form:"customer_email" json:"customer_email,omitempty"`
	// Controls what fields on Customer can be updated by the Checkout Session. Can only be provided when `customer` is provided.
	CustomerUpdate *CheckoutSessionCustomerUpdateParams `form:"customer_update" json:"customer_update,omitempty"`
	// Collect additional information from your customer using custom fields. Up to 3 fields are supported. You can't set this parameter if `ui_mode` is `elements`.
	CustomFields []*CheckoutSessionCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// Options keyed by custom payment method type IDs (e.g., `cpmt_123`). Each ID must belong to your account and be included in `custom_payment_method_types`. Only available in `payment` mode.
	CustomPaymentMethodOptions map[string]*CheckoutSessionCustomPaymentMethodOptionsParams `form:"custom_payment_method_options" json:"custom_payment_method_options,omitempty"`
	// A list of custom payment methods (e.g., `cpmt_123`) this Checkout Session can accept.
	//
	// You can add custom payment methods to your account through the dashboard under Settings > Custom Payment Methods.
	//
	// Read more about custom payment methods in checkout in our [custom payment method types guide](https://docs.stripe.com/payments/payment-methods/custom-payment-methods).
	CustomPaymentMethodTypes []*string `form:"custom_payment_method_types" json:"custom_payment_method_types,omitempty"`
	// Display additional text for your customers using custom text. You can't set this parameter if `ui_mode` is `elements`.
	CustomText *CheckoutSessionCustomTextParams `form:"custom_text" json:"custom_text,omitempty"`
	// The coupon or promotion code to apply to this Session. Currently, only up to one may be specified.
	Discounts []*CheckoutSessionDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// A list of the types of payment methods (e.g., `card`) that should be excluded from this Checkout Session. This should only be used when payment methods for this Checkout Session are managed through the [Stripe Dashboard](https://dashboard.stripe.com/settings/payment_methods).
	ExcludedPaymentMethodTypes []*string `form:"excluded_payment_method_types" json:"excluded_payment_method_types,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The Epoch time in seconds at which the Checkout Session will expire. It can be anywhere from 30 minutes to 24 hours after Checkout Session creation. By default, this value is 24 hours from creation.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
	// The integration identifier for this Checkout Session. Multiple Checkout Sessions can have the same integration identifier.
	IntegrationIdentifier *string `form:"integration_identifier" json:"integration_identifier,omitempty"`
	// Generate a post-purchase Invoice for one-time payments.
	//
	// You can't use `invoice_creation` with manual capture. If you set `payment_intent_data.capture_method` to `manual`, omit `invoice_creation`.
	// For supported payment methods, [capture the Session's PaymentIntent](https://docs.stripe.com/api/payment_intents/capture) when its status is `requires_capture` and before the authorization expires.
	InvoiceCreation *CheckoutSessionInvoiceCreationParams `form:"invoice_creation" json:"invoice_creation,omitempty"`
	// A list of items the customer will purchase.
	Items []*CheckoutSessionItemParams `form:"items" json:"items,omitempty"`
	// A list of items the customer is purchasing. Use this parameter to pass one-time or recurring [Prices](https://docs.stripe.com/api/prices). The parameter is required for `payment` and `subscription` mode.
	//
	// For `payment` mode, there is a maximum of 100 line items, however it is recommended to consolidate line items if there are more than a few dozen.
	//
	// For `subscription` mode, there is a maximum of 20 line items with recurring Prices and 20 line items with one-time Prices. Line items with one-time Prices will be on the initial invoice only.
	LineItems []*CheckoutSessionLineItemParams `form:"line_items" json:"line_items,omitempty"`
	// The IETF language tag of the locale Checkout is displayed in. If blank or `auto`, the browser's locale is used.
	Locale *string `form:"locale" json:"locale,omitempty"`
	// Settings for Managed Payments for this Checkout Session and resulting [PaymentIntents](https://docs.stripe.com/api/payment_intents/object), [Invoices](https://docs.stripe.com/api/invoices/object), and [Subscriptions](https://docs.stripe.com/api/subscriptions/object).
	ManagedPayments *CheckoutSessionManagedPaymentsParams `form:"managed_payments" json:"managed_payments,omitempty"`
	// Advertising attribution information for this Checkout Session. Up to 10 attributions are supported.
	MarketingAttributions []*CheckoutSessionMarketingAttributionParams `form:"marketing_attributions" json:"marketing_attributions,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The mode of the Checkout Session. Pass `subscription` if the Checkout Session includes at least one recurring item.
	Mode *string `form:"mode" json:"mode,omitempty"`
	// Controls name collection settings for the session.
	//
	// You can configure Checkout to collect your customers' business names, individual names, or both. Each name field can be either required or optional.
	//
	// If a [Customer](https://docs.stripe.com/api/customers) is created or provided, the names can be saved to the Customer object as well.
	NameCollection *CheckoutSessionNameCollectionParams `form:"name_collection" json:"name_collection,omitempty"`
	// The account on behalf of which to charge. See the [Connect documentation](https://support.stripe.com/questions/sending-invoices-on-behalf-of-connected-accounts) for details.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// A list of optional items the customer can add to their order at checkout. Use this parameter to pass one-time or recurring [Prices](https://docs.stripe.com/api/prices).
	//
	// There is a maximum of 10 optional items allowed on a Checkout Session, and the existing limits on the number of line items allowed on a Checkout Session apply to the combined number of line items and optional items.
	//
	// For `payment` mode, there is a maximum of 100 combined line items and optional items, however it is recommended to consolidate items if there are more than a few dozen.
	//
	// For `subscription` mode, there is a maximum of 20 line items and optional items with recurring Prices and 20 line items and optional items with one-time Prices.
	//
	// You can't set this parameter if `ui_mode` is `elements` or `form`.
	OptionalItems []*CheckoutSessionOptionalItemParams `form:"optional_items" json:"optional_items,omitempty"`
	// Where the user is coming from. This informs the optimizations that are applied to the session. You can't set this parameter if `ui_mode` is `elements`.
	OriginContext *string `form:"origin_context" json:"origin_context,omitempty"`
	// A subset of parameters to apply to the PaymentIntent for Checkout Sessions in `payment` mode.
	//
	// You can only update these parameters when `ui_mode` is `elements` and while the session is active. If the PaymentIntent requires customer action or confirmation, updating these parameters abandons the current payment attempt and returns the PaymentIntent to `requires_payment_method`. You can't update these parameters after the PaymentIntent begins processing, requires capture, succeeds, or is canceled.
	PaymentIntentData *CheckoutSessionPaymentIntentDataParams `form:"payment_intent_data" json:"payment_intent_data,omitempty"`
	// Specify whether Checkout should collect a payment method. When set to `if_required`, Checkout will not collect a payment method when the total due for the session is 0.
	// This may occur if the Checkout Session includes a free trial or a discount.
	//
	// Can only be set in `subscription` mode. Defaults to `always`.
	//
	// If you'd like information on how to collect a payment method outside of Checkout, read the guide on configuring [subscriptions with a free trial](https://docs.stripe.com/payments/checkout/free-trials).
	PaymentMethodCollection *string `form:"payment_method_collection" json:"payment_method_collection,omitempty"`
	// The ID of the payment method configuration to use with this Checkout session.
	PaymentMethodConfiguration *string `form:"payment_method_configuration" json:"payment_method_configuration,omitempty"`
	// This parameter allows you to set some attributes on the payment method created during a Checkout session.
	PaymentMethodData *CheckoutSessionPaymentMethodDataParams `form:"payment_method_data" json:"payment_method_data,omitempty"`
	// Payment-method-specific configuration.
	PaymentMethodOptions *CheckoutSessionPaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// A subset of parameters to configure the payment for this Checkout Session.
	PaymentSettings *CheckoutSessionPaymentSettingsParams `form:"payment_settings" json:"payment_settings,omitempty"`
	// This property is used to set up permissions for various actions (for example, update) on the CheckoutSession object. Can only be set when creating `embedded_page` or `elements` sessions.
	//
	// For specific permissions, please refer to their dedicated subsections, such as `permissions.update_shipping_details`.
	Permissions *CheckoutSessionPermissionsParams `form:"permissions" json:"permissions,omitempty"`
	// Controls phone number collection settings for the session.
	//
	// We recommend that you review your privacy policy and check with your legal contacts
	// before using this feature. Learn more about [collecting phone numbers with Checkout](https://docs.stripe.com/payments/checkout/phone-numbers).
	PhoneNumberCollection *CheckoutSessionPhoneNumberCollectionParams `form:"phone_number_collection" json:"phone_number_collection,omitempty"`
	// The ID of a pricing experiment assignment from resolve. The line item for the experiment's Product must use its `resolved_price`.
	PricingExperimentAssignment *string `form:"pricing_experiment_assignment" json:"pricing_experiment_assignment,omitempty"`
	// This parameter applies to `ui_mode: embedded_page`. Learn more about the [redirect behavior](https://docs.stripe.com/payments/checkout/custom-success-page?payment-ui=embedded-form) of embedded sessions. Defaults to `always`.
	RedirectOnCompletion *string `form:"redirect_on_completion" json:"redirect_on_completion,omitempty"`
	// The URL to redirect your customer back to after they authenticate or cancel their payment on the
	// payment method's app or site. This parameter is required if `ui_mode` is `embedded_page` or `elements`
	// and redirect-based payment methods are enabled on the session.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
	// Controls saved payment method settings for the session. Only available in `payment` and `subscription` mode.
	SavedPaymentMethodOptions *CheckoutSessionSavedPaymentMethodOptionsParams `form:"saved_payment_method_options" json:"saved_payment_method_options,omitempty"`
	// A subset of parameters to be passed to SetupIntent creation for Checkout Sessions in `setup` mode.
	SetupIntentData *CheckoutSessionSetupIntentDataParams `form:"setup_intent_data" json:"setup_intent_data,omitempty"`
	// When set, provides configuration for Checkout to collect a shipping address from a customer.
	ShippingAddressCollection *CheckoutSessionShippingAddressCollectionParams `form:"shipping_address_collection" json:"shipping_address_collection,omitempty"`
	// The shipping rate options to apply to this Session. Up to a maximum of 5.
	ShippingOptions []*CheckoutSessionShippingOptionParams `form:"shipping_options" json:"shipping_options,omitempty"`
	// Describes the type of transaction being performed by Checkout in order
	// to customize relevant text on the page, such as the submit button.
	//  `submit_type` can only be specified on Checkout Sessions in
	// `payment` or `subscription` mode. If blank or `auto`, `pay` is used for
	// `payment` mode sessions and `subscribe` for `subscription` mode sessions.
	// You can't set this parameter if `ui_mode` is `elements`.
	SubmitType *string `form:"submit_type" json:"submit_type,omitempty"`
	// A subset of parameters to be passed to subscription creation for Checkout Sessions in `subscription` mode.
	SubscriptionData *CheckoutSessionSubscriptionDataParams `form:"subscription_data" json:"subscription_data,omitempty"`
	// The URL to which Stripe should send customers when payment or setup
	// is complete.
	// This parameter is not allowed if ui_mode is `embedded_page` or `elements`. If you'd like to use
	// information from the successful Checkout Session on your page, read the
	// guide on [customizing your success page](https://docs.stripe.com/payments/checkout/custom-success-page).
	SuccessURL *string `form:"success_url" json:"success_url,omitempty"`
	// Controls tax ID collection during checkout.
	TaxIDCollection *CheckoutSessionTaxIDCollectionParams `form:"tax_id_collection" json:"tax_id_collection,omitempty"`
	// The UI mode of the Session. Defaults to `hosted_page`.
	UIMode *string `form:"ui_mode" json:"ui_mode,omitempty"`
	// Wallet-specific configuration.
	WalletOptions *CheckoutSessionWalletOptionsParams `form:"wallet_options" json:"wallet_options,omitempty"`
	UnsetFields   []CheckoutSessionParamsUnsetField   `form:"-" json:"-"`
}

// CheckoutSessionParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionParams.
type CheckoutSessionParamsUnsetField string

const (
	CheckoutSessionParamsUnsetFieldDiscounts       CheckoutSessionParamsUnsetField = "discounts"
	CheckoutSessionParamsUnsetFieldMetadata        CheckoutSessionParamsUnsetField = "metadata"
	CheckoutSessionParamsUnsetFieldShippingOptions CheckoutSessionParamsUnsetField = "shipping_options"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionParams) AddUnsetField(field CheckoutSessionParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *CheckoutSessionParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The shipping details to apply to this Session.
type CheckoutSessionCollectedInformationShippingDetailsParams struct {
	// The address of the customer
	Address *AddressParams `form:"address" json:"address"`
	// The name of customer
	Name *string `form:"name" json:"name"`
}

// Information about the customer collected within the Checkout Session. Can only be set when updating `embedded_page` or `elements` sessions.
type CheckoutSessionCollectedInformationParams struct {
	// The shipping details to apply to this Session.
	ShippingDetails *CheckoutSessionCollectedInformationShippingDetailsParams `form:"shipping_details" json:"shipping_details,omitempty"`
}

// When retrieving a Checkout Session, expanding line_items includes only the first 10 items. Check has_more and use this endpoint to retrieve the remaining items with pagination.
type CheckoutSessionListLineItemsParams struct {
	ListParams `form:"*"`
	// Unique identifier for the object.
	Session *string `form:"-"` // Included in URL
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CheckoutSessionListLineItemsParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// A subset of parameters to be passed to PaymentIntent creation for Checkout Sessions in `payment` mode.
type CheckoutSessionApprovePaymentIntentDataParams struct {
	// The amount of the application fee (if any) that will be requested to be applied to the payment and transferred to the application owner's Stripe account. The amount of the application fee collected will be capped at the total amount captured. For more information, see the PaymentIntents [use case for connected accounts](https://docs.stripe.com/payments/connected-accounts).
	ApplicationFeeAmount *int64 `form:"application_fee_amount" json:"application_fee_amount,omitempty"`
}

// Card-specific payment method options. Use this to control 3D Secure behavior during approval.
type CheckoutSessionApprovePaymentMethodOptionsCardParams struct {
	// We recommend that you rely on our SCA Engine to automatically prompt your customers for
	// authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication).
	// However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this
	// option. When supplied during approval, this value overrides the 3D Secure preference of the
	// Checkout Session's underlying Intent. If omitted, Checkout does not modify the existing preference.
	// Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds)
	// for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure *string `form:"request_three_d_secure" json:"request_three_d_secure,omitempty"`
}

// Payment method-specific configuration to apply to the Checkout Session during approval. Currently only supports `card` payment method options.
type CheckoutSessionApprovePaymentMethodOptionsParams struct {
	// Card-specific payment method options. Use this to control 3D Secure behavior during approval.
	Card *CheckoutSessionApprovePaymentMethodOptionsCardParams `form:"card" json:"card,omitempty"`
}

// A subset of parameters to be passed to subscription creation for Checkout Sessions in `subscription` mode.
type CheckoutSessionApproveSubscriptionDataParams struct {
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the application owner's Stripe account. To use an application fee percent, the checkout session must be made on behalf of another account, using the `Stripe-Account` header or an OAuth key, or have `subscription_data.transfer_data.destination` set. For more information, see the application fees [documentation](https://docs.stripe.com/connect/subscriptions#collect-fees).
	ApplicationFeePercent *float64 `form:"application_fee_percent" json:"application_fee_percent,omitempty"`
}

// Approves a customer's attempt to pay for a Checkout Session with approval_method set to manual.
type CheckoutSessionApproveParams struct {
	Params `form:"*"`
	// The ID of the customer's attempt to pay to approve.
	Attempt *string `form:"attempt" json:"attempt"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A subset of parameters to be passed to PaymentIntent creation for Checkout Sessions in `payment` mode.
	PaymentIntentData *CheckoutSessionApprovePaymentIntentDataParams `form:"payment_intent_data" json:"payment_intent_data,omitempty"`
	// Payment method-specific configuration to apply to the Checkout Session during approval. Currently only supports `card` payment method options.
	PaymentMethodOptions *CheckoutSessionApprovePaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// The URL to redirect your customer back to after they authenticate or cancel their payment on the
	// payment method's app or site. This parameter is allowed and required if and only if you did not
	// set the return URL during Checkout Session creation or in `checkout.confirm()` in Stripe.js.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
	// A subset of parameters to be passed to subscription creation for Checkout Sessions in `subscription` mode.
	SubscriptionData *CheckoutSessionApproveSubscriptionDataParams `form:"subscription_data" json:"subscription_data,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CheckoutSessionApproveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// A Checkout Session can be expired when it is in one of these statuses: open
//
// After it expires, a customer can't complete a Checkout Session and customers loading the Checkout Session see a message saying the Checkout Session is expired.
type CheckoutSessionExpireParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CheckoutSessionExpireParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Settings for price localization with [Adaptive Pricing](https://docs.stripe.com/payments/checkout/adaptive-pricing).
type CheckoutSessionCreateAdaptivePricingParams struct {
	// If set to `true`, Adaptive Pricing is available on [eligible sessions](https://docs.stripe.com/payments/currencies/localize-prices/adaptive-pricing?payment-ui=stripe-hosted#restrictions). Defaults to your [dashboard setting](https://dashboard.stripe.com/settings/adaptive-pricing).
	Enabled *bool `form:"enabled" json:"enabled,omitempty"`
}

// Configure a Checkout Session that can be used to recover an expired session.
type CheckoutSessionCreateAfterExpirationRecoveryParams struct {
	// Enables user redeemable promotion codes on the recovered Checkout Sessions. Defaults to `false`
	AllowPromotionCodes *bool `form:"allow_promotion_codes" json:"allow_promotion_codes,omitempty"`
	// If `true`, a recovery URL will be generated to recover this Checkout Session if it
	// expires before a successful transaction is completed. It will be attached to the
	// Checkout Session object upon expiration.
	Enabled *bool `form:"enabled" json:"enabled"`
}

// Configure actions after a Checkout Session has expired. You can't set this parameter if `ui_mode` is `elements` or `form`.
type CheckoutSessionCreateAfterExpirationParams struct {
	// Configure a Checkout Session that can be used to recover an expired session.
	Recovery *CheckoutSessionCreateAfterExpirationRecoveryParams `form:"recovery" json:"recovery,omitempty"`
}

// Settings for calculating and adding a pass-through fee (a convenience or service fee) to this session.
type CheckoutSessionCreateAutomaticPassThroughFeeParams struct {
	// Whether the fee is calculated on the amount due before or after tax. Required when `enabled` is `true`.
	CalculationBasis *string `form:"calculation_basis" json:"calculation_basis,omitempty"`
	// Set to `true` to calculate a pass-through fee using the customer's payment method details and location.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The type of fee to calculate. Required when `enabled` is `true`.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for automatic surcharge calculation for this session.
type CheckoutSessionCreateAutomaticSurchargeParams struct {
	// Determines which amount serves as the basis for calculating the surcharge.
	CalculationBasis *string `form:"calculation_basis" json:"calculation_basis,omitempty"`
	// Set to `true` to calculate surcharge automatically using the customer's card details and location.
	Enabled *bool `form:"enabled" json:"enabled"`
	// Specifies whether the surcharge is considered inclusive or exclusive of taxes.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type CheckoutSessionCreateAutomaticTaxLiabilityParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Settings for automatic tax lookup for this session and resulting payments, invoices, and subscriptions.
type CheckoutSessionCreateAutomaticTaxParams struct {
	// Controls how much address information Checkout collects when [automatic_tax](https://stripe.com/docs/api/checkout/sessions/object#checkout_session_object-automatic_tax-enabled) is enabled.
	//
	// Defaults to `full`, which collects the address fields needed for the most accurate tax calculation. Set to `minimal` to collect only the fields required for tax in the buyer's country, accepting potentially less precise tax calculation in exchange for a streamlined form.
	//
	// Only honored when `automatic_tax.enabled` is `true`, `billing_address_collection` is `auto`, the resolved tax address source is the session billing address, and `ui_mode` is `form`.
	AddressCollectionPrecision *string `form:"address_collection_precision" json:"address_collection_precision,omitempty"`
	// Set to `true` to [calculate tax automatically](https://docs.stripe.com/tax) using the customer's location.
	//
	// Enabling this parameter causes Checkout to collect any billing address information necessary for tax calculation.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *CheckoutSessionCreateAutomaticTaxLiabilityParams `form:"liability" json:"liability,omitempty"`
}

// The icon for the Checkout Session. For best results, use a square image.
type CheckoutSessionCreateBrandingSettingsIconParams struct {
	// The ID of a [File upload](https://stripe.com/docs/api/files) representing the icon. Purpose must be `business_icon`. Required if `type` is `file` and disallowed otherwise.
	File *string `form:"file" json:"file,omitempty"`
	// The type of image for the icon. Must be one of `file` or `url`.
	Type *string `form:"type" json:"type"`
	// The URL of the image. Required if `type` is `url` and disallowed otherwise.
	URL *string `form:"url" json:"url,omitempty"`
}

// The logo for the Checkout Session.
type CheckoutSessionCreateBrandingSettingsLogoParams struct {
	// The ID of a [File upload](https://stripe.com/docs/api/files) representing the logo. Purpose must be `business_logo`. Required if `type` is `file` and disallowed otherwise.
	File *string `form:"file" json:"file,omitempty"`
	// The type of image for the logo. Must be one of `file` or `url`.
	Type *string `form:"type" json:"type"`
	// The URL of the image. Required if `type` is `url` and disallowed otherwise.
	URL *string `form:"url" json:"url,omitempty"`
}

// The branding settings for the Checkout Session. This parameter is not allowed if ui_mode is `elements`.
type CheckoutSessionCreateBrandingSettingsParams struct {
	// A hex color value starting with `#` representing the background color for the Checkout Session.
	BackgroundColor *string `form:"background_color" json:"background_color,omitempty"`
	// The border style for the Checkout Session.
	BorderStyle *string `form:"border_style" json:"border_style,omitempty"`
	// A hex color value starting with `#` representing the button color for the Checkout Session.
	ButtonColor *string `form:"button_color" json:"button_color,omitempty"`
	// A string to override the business name shown on the Checkout Session. This only shows at the top of the Checkout page, and your business name still appears in terms, receipts, and other places.
	DisplayName *string `form:"display_name" json:"display_name,omitempty"`
	// The font family for the Checkout Session corresponding to one of the [supported font families](https://docs.stripe.com/payments/checkout/customization/appearance?payment-ui=stripe-hosted#font-compatibility).
	FontFamily *string `form:"font_family" json:"font_family,omitempty"`
	// The icon for the Checkout Session. For best results, use a square image.
	Icon *CheckoutSessionCreateBrandingSettingsIconParams `form:"icon" json:"icon,omitempty"`
	// The logo for the Checkout Session.
	Logo        *CheckoutSessionCreateBrandingSettingsLogoParams        `form:"logo" json:"logo,omitempty"`
	UnsetFields []CheckoutSessionCreateBrandingSettingsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionCreateBrandingSettingsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreateBrandingSettingsParams.
type CheckoutSessionCreateBrandingSettingsParamsUnsetField string

const (
	CheckoutSessionCreateBrandingSettingsParamsUnsetFieldBackgroundColor CheckoutSessionCreateBrandingSettingsParamsUnsetField = "background_color"
	CheckoutSessionCreateBrandingSettingsParamsUnsetFieldBorderStyle     CheckoutSessionCreateBrandingSettingsParamsUnsetField = "border_style"
	CheckoutSessionCreateBrandingSettingsParamsUnsetFieldButtonColor     CheckoutSessionCreateBrandingSettingsParamsUnsetField = "button_color"
	CheckoutSessionCreateBrandingSettingsParamsUnsetFieldFontFamily      CheckoutSessionCreateBrandingSettingsParamsUnsetField = "font_family"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreateBrandingSettingsParams) AddUnsetField(field CheckoutSessionCreateBrandingSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Determines the display of payment method reuse agreement text in the UI. If set to `hidden`, it will hide legal text related to the reuse of a payment method.
type CheckoutSessionCreateConsentCollectionPaymentMethodReuseAgreementParams struct {
	// Determines the position and visibility of the payment method reuse agreement in the UI. When set to `auto`, Stripe's
	// defaults will be used. When set to `hidden`, the payment method reuse agreement text will always be hidden in the UI.
	Position *string `form:"position" json:"position"`
}

// Configure fields for the Checkout Session to gather active consent from customers.
type CheckoutSessionCreateConsentCollectionParams struct {
	// Determines the display of payment method reuse agreement text in the UI. If set to `hidden`, it will hide legal text related to the reuse of a payment method.
	PaymentMethodReuseAgreement *CheckoutSessionCreateConsentCollectionPaymentMethodReuseAgreementParams `form:"payment_method_reuse_agreement" json:"payment_method_reuse_agreement,omitempty"`
	// If set to `auto`, enables the collection of customer consent for promotional communications. The Checkout
	// Session will determine whether to display an option to opt into promotional communication
	// from the merchant depending on the customer's locale. Only available to US merchants and US customers.
	Promotions *string `form:"promotions" json:"promotions,omitempty"`
	// If set to `required`, it requires customers to check a terms of service checkbox before being able to pay.
	// There must be a valid terms of service URL set in your [Dashboard settings](https://dashboard.stripe.com/settings/public).
	TermsOfService *string `form:"terms_of_service" json:"terms_of_service,omitempty"`
}

// The options available for the customer to select. Up to 200 options allowed.
type CheckoutSessionCreateCustomFieldDropdownOptionParams struct {
	// The label for the option, displayed to the customer. Up to 100 characters.
	Label *string `form:"label" json:"label"`
	// The value for this option, not displayed to the customer, used by your integration to reconcile the option selected by the customer. Must be unique to this option, alphanumeric, and up to 100 characters.
	Value *string `form:"value" json:"value"`
}

// Configuration for `type=dropdown` fields.
type CheckoutSessionCreateCustomFieldDropdownParams struct {
	// The value that pre-fills the field on the payment page. Must match a `value` in the `options` array.
	DefaultValue *string `form:"default_value" json:"default_value,omitempty"`
	// The options available for the customer to select. Up to 200 options allowed.
	Options []*CheckoutSessionCreateCustomFieldDropdownOptionParams `form:"options" json:"options"`
}

// The label for the field, displayed to the customer.
type CheckoutSessionCreateCustomFieldLabelParams struct {
	// Custom text for the label, displayed to the customer. Up to 100 characters.
	Custom *string `form:"custom" json:"custom"`
	// The type of the label.
	Type *string `form:"type" json:"type"`
}

// Configuration for `type=numeric` fields.
type CheckoutSessionCreateCustomFieldNumericParams struct {
	// The value that pre-fills the field on the payment page.
	DefaultValue *string `form:"default_value" json:"default_value,omitempty"`
	// The maximum character length constraint for the customer's input.
	MaximumLength *int64 `form:"maximum_length" json:"maximum_length,omitempty"`
	// The minimum character length requirement for the customer's input.
	MinimumLength *int64 `form:"minimum_length" json:"minimum_length,omitempty"`
}

// Configuration for `type=text` fields.
type CheckoutSessionCreateCustomFieldTextParams struct {
	// The value that pre-fills the field on the payment page.
	DefaultValue *string `form:"default_value" json:"default_value,omitempty"`
	// The maximum character length constraint for the customer's input.
	MaximumLength *int64 `form:"maximum_length" json:"maximum_length,omitempty"`
	// The minimum character length requirement for the customer's input.
	MinimumLength *int64 `form:"minimum_length" json:"minimum_length,omitempty"`
}

// Collect additional information from your customer using custom fields. Up to 3 fields are supported. You can't set this parameter if `ui_mode` is `elements`.
type CheckoutSessionCreateCustomFieldParams struct {
	// Configuration for `type=dropdown` fields.
	Dropdown *CheckoutSessionCreateCustomFieldDropdownParams `form:"dropdown" json:"dropdown,omitempty"`
	// String of your choice that your integration can use to reconcile this field. Must be unique to this field, contain only ASCII letters, digits, underscores, or hyphens, and be up to 200 characters.
	Key *string `form:"key" json:"key"`
	// The label for the field, displayed to the customer.
	Label *CheckoutSessionCreateCustomFieldLabelParams `form:"label" json:"label"`
	// Configuration for `type=numeric` fields.
	Numeric *CheckoutSessionCreateCustomFieldNumericParams `form:"numeric" json:"numeric,omitempty"`
	// Whether the customer is required to complete the field before completing the Checkout Session. Defaults to `false`.
	Optional *bool `form:"optional" json:"optional,omitempty"`
	// Configuration for `type=text` fields.
	Text *CheckoutSessionCreateCustomFieldTextParams `form:"text" json:"text,omitempty"`
	// The type of the field.
	Type *string `form:"type" json:"type"`
}

// Options keyed by custom payment method type IDs (e.g., `cpmt_123`). Each ID must belong to your account and be included in `custom_payment_method_types`. Only available in `payment` mode.
type CheckoutSessionCreateCustomPaymentMethodOptionsParams struct {
	// Use `off_session` to set up this custom payment method for future payments when the customer is absent. Use `none` to disable setup for future usage.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Custom text that should be displayed after the payment confirmation button.
type CheckoutSessionCreateCustomTextAfterSubmitParams struct {
	// Text can be up to 1200 characters in length.
	Message *string `form:"message" json:"message"`
}

// Custom text that should be displayed alongside shipping address collection.
type CheckoutSessionCreateCustomTextShippingAddressParams struct {
	// Text can be up to 1200 characters in length.
	Message *string `form:"message" json:"message"`
}

// Custom text that should be displayed alongside the payment confirmation button.
type CheckoutSessionCreateCustomTextSubmitParams struct {
	// Text can be up to 1200 characters in length.
	Message *string `form:"message" json:"message"`
}

// Custom text that should be displayed in place of the default terms of service agreement text.
type CheckoutSessionCreateCustomTextTermsOfServiceAcceptanceParams struct {
	// Text can be up to 1200 characters in length.
	Message *string `form:"message" json:"message"`
}

// Display additional text for your customers using custom text. You can't set this parameter if `ui_mode` is `elements`.
type CheckoutSessionCreateCustomTextParams struct {
	// Custom text that should be displayed after the payment confirmation button.
	AfterSubmit *CheckoutSessionCreateCustomTextAfterSubmitParams `form:"after_submit" json:"after_submit,omitempty"`
	// Custom text that should be displayed alongside shipping address collection.
	ShippingAddress *CheckoutSessionCreateCustomTextShippingAddressParams `form:"shipping_address" json:"shipping_address,omitempty"`
	// Custom text that should be displayed alongside the payment confirmation button.
	Submit *CheckoutSessionCreateCustomTextSubmitParams `form:"submit" json:"submit,omitempty"`
	// Custom text that should be displayed in place of the default terms of service agreement text.
	TermsOfServiceAcceptance *CheckoutSessionCreateCustomTextTermsOfServiceAcceptanceParams `form:"terms_of_service_acceptance" json:"terms_of_service_acceptance,omitempty"`
	UnsetFields              []CheckoutSessionCreateCustomTextParamsUnsetField              `form:"-" json:"-"`
}

// CheckoutSessionCreateCustomTextParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreateCustomTextParams.
type CheckoutSessionCreateCustomTextParamsUnsetField string

const (
	CheckoutSessionCreateCustomTextParamsUnsetFieldAfterSubmit              CheckoutSessionCreateCustomTextParamsUnsetField = "after_submit"
	CheckoutSessionCreateCustomTextParamsUnsetFieldShippingAddress          CheckoutSessionCreateCustomTextParamsUnsetField = "shipping_address"
	CheckoutSessionCreateCustomTextParamsUnsetFieldSubmit                   CheckoutSessionCreateCustomTextParamsUnsetField = "submit"
	CheckoutSessionCreateCustomTextParamsUnsetFieldTermsOfServiceAcceptance CheckoutSessionCreateCustomTextParamsUnsetField = "terms_of_service_acceptance"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreateCustomTextParams) AddUnsetField(field CheckoutSessionCreateCustomTextParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Controls what fields on Customer can be updated by the Checkout Session. Can only be provided when `customer` is provided.
type CheckoutSessionCreateCustomerUpdateParams struct {
	// Describes whether Checkout saves the billing address onto `customer.address`.
	// To always collect a full billing address, use `billing_address_collection`. Defaults to `never`.
	Address *string `form:"address" json:"address,omitempty"`
	// Describes whether Checkout saves the name onto `customer.name`. Defaults to `never`.
	Name *string `form:"name" json:"name,omitempty"`
	// Describes whether Checkout saves shipping information onto `customer.shipping`.
	// To collect shipping information, use `shipping_address_collection`. Defaults to `never`.
	Shipping *string `form:"shipping" json:"shipping,omitempty"`
}

// Data used to generate a new [Coupon](https://docs.stripe.com/api/coupon) object inline. One of `coupon` or `coupon_data` is required when updating discounts.
type CheckoutSessionCreateDiscountCouponDataParams struct {
	// A positive integer representing the amount to subtract from an invoice total (required if `percent_off` is not passed).
	AmountOff *int64 `form:"amount_off" json:"amount_off,omitempty"`
	// Three-letter [ISO code for the currency](https://stripe.com/docs/currencies) of the `amount_off` parameter (required if `amount_off` is passed).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Specifies how long the discount will be in effect if used on a subscription. Defaults to `once`.
	Duration *string `form:"duration" json:"duration,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Name of the coupon displayed to customers on, for instance invoices, or receipts. By default the `id` is shown if `name` is not set.
	Name *string `form:"name" json:"name,omitempty"`
	// A positive float larger than 0, and smaller or equal to 100, that represents the discount the coupon will apply (required if `amount_off` is not passed).
	PercentOff  *float64                                                  `form:"percent_off" json:"percent_off,omitempty"`
	UnsetFields []CheckoutSessionCreateDiscountCouponDataParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionCreateDiscountCouponDataParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreateDiscountCouponDataParams.
type CheckoutSessionCreateDiscountCouponDataParamsUnsetField string

const (
	CheckoutSessionCreateDiscountCouponDataParamsUnsetFieldMetadata CheckoutSessionCreateDiscountCouponDataParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreateDiscountCouponDataParams) AddUnsetField(field CheckoutSessionCreateDiscountCouponDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreateDiscountCouponDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The coupon or promotion code to apply to this Session. Currently, only up to one may be specified.
type CheckoutSessionCreateDiscountParams struct {
	// The ID of the coupon to apply to this Session.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// Data used to generate a new [Coupon](https://docs.stripe.com/api/coupon) object inline. One of `coupon` or `coupon_data` is required when updating discounts.
	CouponData *CheckoutSessionCreateDiscountCouponDataParams `form:"coupon_data" json:"coupon_data,omitempty"`
	// The ID of a promotion code to apply to this Session.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// Default custom fields to be displayed on invoices for this customer.
type CheckoutSessionCreateInvoiceCreationInvoiceDataCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type CheckoutSessionCreateInvoiceCreationInvoiceDataIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Default options for invoice PDF rendering for this customer.
type CheckoutSessionCreateInvoiceCreationInvoiceDataRenderingOptionsParams struct {
	// How line-item prices and amounts will be displayed with respect to tax on invoice PDFs. One of `exclude_tax` or `include_inclusive_tax`. `include_inclusive_tax` will include inclusive tax (and exclude exclusive tax) in invoice PDF amounts. `exclude_tax` will exclude all tax (inclusive and exclusive alike) from invoice PDF amounts.
	AmountTaxDisplay *string `form:"amount_tax_display" json:"amount_tax_display,omitempty"`
	// ID of the invoice rendering template to use for this invoice.
	Template *string `form:"template" json:"template,omitempty"`
	// The specific version of the invoice rendering template to use for this invoice. If not specified, the latest version of the template will be used. Only available in unified mode.
	TemplateVersion *int64                                                                            `form:"template_version" json:"template_version,omitempty"`
	UnsetFields     []CheckoutSessionCreateInvoiceCreationInvoiceDataRenderingOptionsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionCreateInvoiceCreationInvoiceDataRenderingOptionsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreateInvoiceCreationInvoiceDataRenderingOptionsParams.
type CheckoutSessionCreateInvoiceCreationInvoiceDataRenderingOptionsParamsUnsetField string

const (
	CheckoutSessionCreateInvoiceCreationInvoiceDataRenderingOptionsParamsUnsetFieldAmountTaxDisplay CheckoutSessionCreateInvoiceCreationInvoiceDataRenderingOptionsParamsUnsetField = "amount_tax_display"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreateInvoiceCreationInvoiceDataRenderingOptionsParams) AddUnsetField(field CheckoutSessionCreateInvoiceCreationInvoiceDataRenderingOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Parameters passed when creating invoices for payment-mode Checkout Sessions.
type CheckoutSessionCreateInvoiceCreationInvoiceDataParams struct {
	// The account tax IDs associated with the invoice.
	AccountTaxIDs []*string `form:"account_tax_ids" json:"account_tax_ids,omitempty"`
	// Default custom fields to be displayed on invoices for this customer.
	CustomFields []*CheckoutSessionCreateInvoiceCreationInvoiceDataCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Default footer to be displayed on invoices for this customer.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer *CheckoutSessionCreateInvoiceCreationInvoiceDataIssuerParams `form:"issuer" json:"issuer,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Default options for invoice PDF rendering for this customer.
	RenderingOptions *CheckoutSessionCreateInvoiceCreationInvoiceDataRenderingOptionsParams `form:"rendering_options" json:"rendering_options,omitempty"`
	UnsetFields      []CheckoutSessionCreateInvoiceCreationInvoiceDataParamsUnsetField      `form:"-" json:"-"`
}

// CheckoutSessionCreateInvoiceCreationInvoiceDataParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreateInvoiceCreationInvoiceDataParams.
type CheckoutSessionCreateInvoiceCreationInvoiceDataParamsUnsetField string

const (
	CheckoutSessionCreateInvoiceCreationInvoiceDataParamsUnsetFieldAccountTaxIDs    CheckoutSessionCreateInvoiceCreationInvoiceDataParamsUnsetField = "account_tax_ids"
	CheckoutSessionCreateInvoiceCreationInvoiceDataParamsUnsetFieldCustomFields     CheckoutSessionCreateInvoiceCreationInvoiceDataParamsUnsetField = "custom_fields"
	CheckoutSessionCreateInvoiceCreationInvoiceDataParamsUnsetFieldRenderingOptions CheckoutSessionCreateInvoiceCreationInvoiceDataParamsUnsetField = "rendering_options"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreateInvoiceCreationInvoiceDataParams) AddUnsetField(field CheckoutSessionCreateInvoiceCreationInvoiceDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreateInvoiceCreationInvoiceDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Generate a post-purchase Invoice for one-time payments.
//
// You can't use `invoice_creation` with manual capture. If you set `payment_intent_data.capture_method` to `manual`, omit `invoice_creation`.
// For supported payment methods, [capture the Session's PaymentIntent](https://docs.stripe.com/api/payment_intents/capture) when its status is `requires_capture` and before the authorization expires.
type CheckoutSessionCreateInvoiceCreationParams struct {
	// Set to `true` to enable invoice creation.
	Enabled *bool `form:"enabled" json:"enabled"`
	// Parameters passed when creating invoices for payment-mode Checkout Sessions.
	InvoiceData *CheckoutSessionCreateInvoiceCreationInvoiceDataParams `form:"invoice_data" json:"invoice_data,omitempty"`
}

// When and how many credits become available.
type CheckoutSessionCreateItemMetronomeCommitCommitAccessScheduleScheduleItemParams struct {
	// The access amount in credit_type_id units.
	Amount *decimal.Decimal `form:"amount" json:"amount"`
	// Hour-aligned RFC 3339 timestamp in UTC at which access to the balance amount ends (exclusive).
	EndingBefore *string `form:"ending_before" json:"ending_before"`
	// Hour-aligned RFC 3339 timestamp in UTC at which access to the balance amount starts (inclusive).
	StartingAt *string `form:"starting_at" json:"starting_at"`
}

// Sets the balance amount and release schedule. Mutually exclusive with `commit_options`.
type CheckoutSessionCreateItemMetronomeCommitCommitAccessScheduleParams struct {
	// The fixed price the buyer pays, in minor currency units.
	PriceAmount *int64 `form:"price_amount" json:"price_amount"`
	// When and how many credits become available.
	ScheduleItems []*CheckoutSessionCreateItemMetronomeCommitCommitAccessScheduleScheduleItemParams `form:"schedule_items" json:"schedule_items"`
}

// Optionally let the buyer enter a custom access amount.
type CheckoutSessionCreateItemMetronomeCommitCommitCommitOptionsCustomAmountParams struct {
	// Must be `true` when `custom_amount` is present. Omit `custom_amount` to disable custom amounts.
	Enabled *bool `form:"enabled" json:"enabled"`
	// Maximum `access_amount` the customer can enter. Defaults to `999999999999999` when omitted.
	Maximum *int64 `form:"maximum" json:"maximum,omitempty"`
	// Minimum `access_amount` the customer can enter. Defaults to `1` when omitted.
	Minimum *int64 `form:"minimum" json:"minimum,omitempty"`
}

// Volume-based discount tiers.
type CheckoutSessionCreateItemMetronomeCommitCommitCommitOptionsDiscountTierParams struct {
	// Percentage discount applied to the full access_amount when it falls in this tier.
	DiscountPercentage *int64 `form:"discount_percentage" json:"discount_percentage"`
	// Upper bound (inclusive) in credit_type_id units. Use `inf` to define an unbounded tier.
	UpTo    *int64 `form:"up_to" json:"up_to"`
	UpToInf *bool  `form:"-"` // See custom AppendTo
}

// AppendTo implements custom encoding logic for CheckoutSessionCreateItemMetronomeCommitCommitCommitOptionsDiscountTierParams.
func (p *CheckoutSessionCreateItemMetronomeCommitCommitCommitOptionsDiscountTierParams) AppendTo(body *form.Values, keyParts []string) {
	if BoolValue(p.UpToInf) {
		body.Add(form.FormatKey(append(keyParts, "up_to")), "inf")
	}
}

// Access-amount presets for the buyer to choose from.
type CheckoutSessionCreateItemMetronomeCommitCommitCommitOptionsOptionParams struct {
	// The access amount for this option, in credit_type_id units.
	AccessAmount *int64 `form:"access_amount" json:"access_amount"`
	// Whether this option is pre-selected in the Checkout UI. At most one option may be marked true.
	DefaultOption *bool `form:"default_option" json:"default_option,omitempty"`
}

// Customer selects the balance amount to purchase. Mutually exclusive with `access_schedule`.
type CheckoutSessionCreateItemMetronomeCommitCommitCommitOptionsParams struct {
	// Optionally let the buyer enter a custom access amount.
	CustomAmount *CheckoutSessionCreateItemMetronomeCommitCommitCommitOptionsCustomAmountParams `form:"custom_amount" json:"custom_amount,omitempty"`
	// Volume-based discount tiers.
	DiscountTiers []*CheckoutSessionCreateItemMetronomeCommitCommitCommitOptionsDiscountTierParams `form:"discount_tiers" json:"discount_tiers,omitempty"`
	// When access for the purchased credits ends. Hour-aligned UTC timestamp.
	EndingBefore *string `form:"ending_before" json:"ending_before"`
	// Access-amount presets for the buyer to choose from.
	Options []*CheckoutSessionCreateItemMetronomeCommitCommitCommitOptionsOptionParams `form:"options" json:"options"`
	// When access for the purchased credits starts. Hour-aligned UTC timestamp.
	StartingAt *string `form:"starting_at" json:"starting_at"`
}

// Usage filters that determine what draws down the commit. If multiple specifiers are provided, a product only needs to match one. Mutually exclusive with `applicable_metronome_products` and `applicable_metronome_product_tags`. If `applicable_metronome_products`, `applicable_metronome_product_tags`, and `specifiers` are all omitted, the commit applies to all products. See Metronome's [specifiers](https://docs.metronome.com/api-reference/contracts/edit-a-contract#body-add-commits-items-specifiers).
type CheckoutSessionCreateItemMetronomeCommitCommitSpecifierParams struct {
	// Key-value pairs for presentation group filters.
	PresentationGroupValues map[string]string `form:"presentation_group_values" json:"presentation_group_values,omitempty"`
	// Key-value pairs for pricing group filters.
	PricingGroupValues map[string]string `form:"pricing_group_values" json:"pricing_group_values,omitempty"`
	// Metronome product ID to scope this specifier to.
	ProductID *string `form:"product_id" json:"product_id,omitempty"`
	// Metronome product tags to scope this specifier to. A product matches this filter only if it has all specified tags.
	ProductTags []*string `form:"product_tags" json:"product_tags,omitempty"`
}

// Tax details for this commit. If omitted, Stripe uses the tax code from the Stripe product linked to the Metronome commit product. If there is no linked Stripe product or the Stripe product has no tax code configured, the [preset tax rate on your account](https://docs.stripe.com/api/tax/settings/object#tax_settings_object-defaults-tax_code) will be used. If provided, `tax_code` is required.
type CheckoutSessionCreateItemMetronomeCommitCommitTaxDetailsParams struct {
	// Stripe [tax code](https://docs.stripe.com/tax/tax-codes) for this commit (for example, `txcd_10103000`). If the linked Stripe Product has a tax code, this value must match it.
	TaxCode *string `form:"tax_code" json:"tax_code"`
}

// The list of commits to create for this Metronome contract.
type CheckoutSessionCreateItemMetronomeCommitCommitParams struct {
	// Sets the balance amount and release schedule. Mutually exclusive with `commit_options`.
	AccessSchedule *CheckoutSessionCreateItemMetronomeCommitCommitAccessScheduleParams `form:"access_schedule" json:"access_schedule,omitempty"`
	// Metronome product IDs this commit can be drawn down against. Mutually exclusive with `specifiers`. If `applicable_metronome_products`, `applicable_metronome_product_tags`, and `specifiers` are all omitted, the commit applies to all products. See Metronome's [applicable_product_ids](https://docs.metronome.com/api-reference/contracts/edit-a-contract#body-add-commits-items-applicable-product-ids).
	ApplicableMetronomeProducts []*string `form:"applicable_metronome_products" json:"applicable_metronome_products,omitempty"`
	// Metronome product tags this commit can be drawn down against. A product matches if it has at least one of the specified tags. Mutually exclusive with `specifiers`. If `applicable_metronome_products`, `applicable_metronome_product_tags`, and `specifiers` are all omitted, the commit applies to all products. See Metronome's [applicable_product_tags](https://docs.metronome.com/api-reference/contracts/edit-a-contract#body-add-commits-items-applicable-product-tags).
	ApplicableMetronomeProductTags []*string `form:"applicable_metronome_product_tags" json:"applicable_metronome_product_tags,omitempty"`
	// Customer selects the balance amount to purchase. Mutually exclusive with `access_schedule`.
	CommitOptions *CheckoutSessionCreateItemMetronomeCommitCommitCommitOptionsParams `form:"commit_options" json:"commit_options,omitempty"`
	// The Metronome Custom Pricing Unit credit type ID for this commit, whose access amounts are credit counts. Omit it to price in fiat, where access amounts are in the smallest unit of `price_configuration[currency]`. Fiat credit type IDs are not accepted.
	CreditTypeID *string `form:"credit_type_id" json:"credit_type_id,omitempty"`
	// Key-value pairs forwarded to the Metronome commit's [custom_fields](https://docs.metronome.com/api-reference/contracts/edit-a-contract#body-add-commits-items-custom-fields).
	CustomFields map[string]string `form:"custom_fields" json:"custom_fields,omitempty"`
	// Free-form description. Forwarded to the Metronome commit's description.
	Description *string `form:"description" json:"description,omitempty"`
	// The Metronome product ID for this commit.
	MetronomeProduct *string `form:"metronome_product" json:"metronome_product"`
	// Display name for the commit. Surfaced on the Metronome commit's name.
	Name *string `form:"name" json:"name"`
	// Priority for applying the commit. Lower priority values apply first. Forwarded to Metronome as-is.
	Priority *decimal.Decimal `form:"priority" json:"priority,omitempty"`
	// Specifies which rates are used to draw down the commit. Accepts `commit_rate`, `list_rate`, `COMMIT_RATE`, or `LIST_RATE`.
	RateType *string `form:"rate_type" json:"rate_type,omitempty"`
	// Fraction of unused balance that rolls over on a Metronome contract transition. Must be between `0` and `1`. Forwarded to Metronome as-is.
	RolloverFraction *decimal.Decimal `form:"rollover_fraction" json:"rollover_fraction,omitempty"`
	// Usage filters that determine what draws down the commit. If multiple specifiers are provided, a product only needs to match one. Mutually exclusive with `applicable_metronome_products` and `applicable_metronome_product_tags`. If `applicable_metronome_products`, `applicable_metronome_product_tags`, and `specifiers` are all omitted, the commit applies to all products. See Metronome's [specifiers](https://docs.metronome.com/api-reference/contracts/edit-a-contract#body-add-commits-items-specifiers).
	Specifiers []*CheckoutSessionCreateItemMetronomeCommitCommitSpecifierParams `form:"specifiers" json:"specifiers,omitempty"`
	// Tax details for this commit. If omitted, Stripe uses the tax code from the Stripe product linked to the Metronome commit product. If there is no linked Stripe product or the Stripe product has no tax code configured, the [preset tax rate on your account](https://docs.stripe.com/api/tax/settings/object#tax_settings_object-defaults-tax_code) will be used. If provided, `tax_code` is required.
	TaxDetails *CheckoutSessionCreateItemMetronomeCommitCommitTaxDetailsParams `form:"tax_details" json:"tax_details,omitempty"`
}

// The currency and tax behavior configuration for this commit purchase.
type CheckoutSessionCreateItemMetronomeCommitPriceConfigurationParams struct {
	// The currency for this commit purchase, as an ISO 4217 lowercase string (for example, `usd`).
	Currency *string `form:"currency" json:"currency"`
	// Specifies whether the price is considered inclusive or exclusive of taxes. When omitted and automatic tax is enabled, uses `tax_settings.defaults.tax_behavior`. If no default is set, the request returns an error.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
}

// Configuration for the Metronome commit item.
type CheckoutSessionCreateItemMetronomeCommitParams struct {
	// The list of commits to create for this Metronome contract.
	Commits []*CheckoutSessionCreateItemMetronomeCommitCommitParams `form:"commits" json:"commits"`
	// The Metronome contract ID to associate with this checkout item.
	MetronomeContract *string `form:"metronome_contract" json:"metronome_contract"`
	// The currency and tax behavior configuration for this commit purchase.
	PriceConfiguration *CheckoutSessionCreateItemMetronomeCommitPriceConfigurationParams `form:"price_configuration" json:"price_configuration"`
}

// When set, provides configuration for this item's quantity to be adjusted by the customer during Checkout.
type CheckoutSessionCreateItemOneTimePriceItemAdjustableQuantityParams struct {
	// Set to true if the quantity can be adjusted to any non-negative integer.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The maximum quantity the customer can purchase for the Checkout Session. By default this value is 99. You can specify a value up to 999999.
	Maximum *int64 `form:"maximum" json:"maximum,omitempty"`
	// The minimum quantity the customer must purchase for the Checkout Session. By default this value is 0.
	Minimum *int64 `form:"minimum" json:"minimum,omitempty"`
}

// Tax details for this product, including the [tax code](https://docs.stripe.com/tax/tax-codes) and an optional performance location.
type CheckoutSessionCreateItemOneTimePriceItemPriceDataProductDataTaxDetailsParams struct {
	// A tax location ID. Depending on the [tax code](https://docs.stripe.com/tax/tax-codes), this is required, optional, or not supported.
	PerformanceLocation *string `form:"performance_location" json:"performance_location,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode     *string                                                                                   `form:"tax_code" json:"tax_code,omitempty"`
	UnsetFields []CheckoutSessionCreateItemOneTimePriceItemPriceDataProductDataTaxDetailsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionCreateItemOneTimePriceItemPriceDataProductDataTaxDetailsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreateItemOneTimePriceItemPriceDataProductDataTaxDetailsParams.
type CheckoutSessionCreateItemOneTimePriceItemPriceDataProductDataTaxDetailsParamsUnsetField string

const (
	CheckoutSessionCreateItemOneTimePriceItemPriceDataProductDataTaxDetailsParamsUnsetFieldTaxCode CheckoutSessionCreateItemOneTimePriceItemPriceDataProductDataTaxDetailsParamsUnsetField = "tax_code"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreateItemOneTimePriceItemPriceDataProductDataTaxDetailsParams) AddUnsetField(field CheckoutSessionCreateItemOneTimePriceItemPriceDataProductDataTaxDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
type CheckoutSessionCreateItemOneTimePriceItemPriceDataProductDataParams struct {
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
	TaxDetails *CheckoutSessionCreateItemOneTimePriceItemPriceDataProductDataTaxDetailsParams `form:"tax_details" json:"tax_details,omitempty"`
	// A label that represents units of this product. When set, this will be included in customers' receipts, invoices, Checkout, and the customer portal.
	UnitLabel *string `form:"unit_label" json:"unit_label,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreateItemOneTimePriceItemPriceDataProductDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price` or `price_data` is required.
type CheckoutSessionCreateItemOneTimePriceItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to. One of `product` or `product_data` is required.
	Product *string `form:"product" json:"product,omitempty"`
	// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
	ProductData *CheckoutSessionCreateItemOneTimePriceItemPriceDataProductDataParams `form:"product_data" json:"product_data,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-codes-tax-behavior#set-default-tax-behavior) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A non-negative integer in cents (or local equivalent) representing how much to charge. One of `unit_amount` or `unit_amount_decimal` is required.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// The list of items for the one-time price.
type CheckoutSessionCreateItemOneTimePriceItemParams struct {
	// When set, provides configuration for this item's quantity to be adjusted by the customer during Checkout.
	AdjustableQuantity *CheckoutSessionCreateItemOneTimePriceItemAdjustableQuantityParams `form:"adjustable_quantity" json:"adjustable_quantity,omitempty"`
	// The ID of the [Price](https://docs.stripe.com/api/prices). One of `price` or `price_data` is required.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price` or `price_data` is required.
	PriceData *CheckoutSessionCreateItemOneTimePriceItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// Quantity for this item.
	Quantity *int64 `form:"quantity" json:"quantity"`
	// The [tax rates](https://docs.stripe.com/api/tax_rates) which apply to this line item.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
}

// Configuration for the one-time price item.
type CheckoutSessionCreateItemOneTimePriceParams struct {
	// The one-time price's description, meant to be displayable to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// The list of items for the one-time price.
	Items []*CheckoutSessionCreateItemOneTimePriceItemParams `form:"items" json:"items"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreateItemOneTimePriceParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Configures when the subscription schedule's billing cycle anchors to a specific day of the week or month.
type CheckoutSessionCreateItemSubscriptionBillingCycleAnchorConfigParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configure behavior for flexible billing mode.
type CheckoutSessionCreateItemSubscriptionBillingModeFlexibleParams struct {
	// Controls how invoices and invoice items display proration amounts and discount amounts.
	ProrationDiscounts *string `form:"proration_discounts" json:"proration_discounts,omitempty"`
}

// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
type CheckoutSessionCreateItemSubscriptionBillingModeParams struct {
	// Configure behavior for flexible billing mode.
	Flexible *CheckoutSessionCreateItemSubscriptionBillingModeFlexibleParams `form:"flexible" json:"flexible,omitempty"`
	// Controls the calculation and orchestration of prorations and invoices for subscriptions. If no value is passed, the default is `flexible`.
	Type *string `form:"type" json:"type"`
}

// When set, provides configuration for this item's quantity to be adjusted by the customer during Checkout.
type CheckoutSessionCreateItemSubscriptionItemAdjustableQuantityParams struct {
	// Set to true if the quantity can be adjusted to any non-negative integer.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The maximum quantity the customer can purchase for the Checkout Session. By default this value is 99. You can specify a value up to 999999.
	Maximum *int64 `form:"maximum" json:"maximum,omitempty"`
	// The minimum quantity the customer must purchase for the Checkout Session. By default this value is 0.
	Minimum *int64 `form:"minimum" json:"minimum,omitempty"`
}

// The [Trial Offer](https://docs.stripe.com/api/product-catalog/trial-offer?api-version=2026-03-25.preview) to apply to this subscription item. One of `price`, `price_data` or `current_trial` is required.
type CheckoutSessionCreateItemSubscriptionItemCurrentTrialParams struct {
	// The ID of the [Trial Offer](https://docs.stripe.com/api/product-catalog/trial-offer?api-version=2026-03-25.preview).
	TrialOffer *string `form:"trial_offer" json:"trial_offer"`
}

// Tax details for this product, including the [tax code](https://docs.stripe.com/tax/tax-codes) and an optional performance location.
type CheckoutSessionCreateItemSubscriptionItemPriceDataProductDataTaxDetailsParams struct {
	// A tax location ID. Depending on the [tax code](https://docs.stripe.com/tax/tax-codes), this is required, optional, or not supported.
	PerformanceLocation *string `form:"performance_location" json:"performance_location,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode     *string                                                                                   `form:"tax_code" json:"tax_code,omitempty"`
	UnsetFields []CheckoutSessionCreateItemSubscriptionItemPriceDataProductDataTaxDetailsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionCreateItemSubscriptionItemPriceDataProductDataTaxDetailsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreateItemSubscriptionItemPriceDataProductDataTaxDetailsParams.
type CheckoutSessionCreateItemSubscriptionItemPriceDataProductDataTaxDetailsParamsUnsetField string

const (
	CheckoutSessionCreateItemSubscriptionItemPriceDataProductDataTaxDetailsParamsUnsetFieldTaxCode CheckoutSessionCreateItemSubscriptionItemPriceDataProductDataTaxDetailsParamsUnsetField = "tax_code"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreateItemSubscriptionItemPriceDataProductDataTaxDetailsParams) AddUnsetField(field CheckoutSessionCreateItemSubscriptionItemPriceDataProductDataTaxDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
type CheckoutSessionCreateItemSubscriptionItemPriceDataProductDataParams struct {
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
	TaxDetails *CheckoutSessionCreateItemSubscriptionItemPriceDataProductDataTaxDetailsParams `form:"tax_details" json:"tax_details,omitempty"`
	// A label that represents units of this product. When set, this will be included in customers' receipts, invoices, Checkout, and the customer portal.
	UnitLabel *string `form:"unit_label" json:"unit_label,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreateItemSubscriptionItemPriceDataProductDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The recurring components of a price such as `interval` and `interval_count`.
type CheckoutSessionCreateItemSubscriptionItemPriceDataRecurringParams struct {
	// Specifies billing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between subscription billings. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of three years interval allowed (3 years, 36 months, or 156 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price`, `price_data` or `current_trial` is required.
type CheckoutSessionCreateItemSubscriptionItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to. One of `product` or `product_data` is required.
	Product *string `form:"product" json:"product,omitempty"`
	// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
	ProductData *CheckoutSessionCreateItemSubscriptionItemPriceDataProductDataParams `form:"product_data" json:"product_data,omitempty"`
	// The recurring components of a price such as `interval` and `interval_count`.
	Recurring *CheckoutSessionCreateItemSubscriptionItemPriceDataRecurringParams `form:"recurring" json:"recurring,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-codes-tax-behavior#set-default-tax-behavior) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A non-negative integer in cents (or local equivalent) representing how much to charge. One of `unit_amount` or `unit_amount_decimal` is required.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// The list of items for the subscription.
type CheckoutSessionCreateItemSubscriptionItemParams struct {
	// When set, provides configuration for this item's quantity to be adjusted by the customer during Checkout.
	AdjustableQuantity *CheckoutSessionCreateItemSubscriptionItemAdjustableQuantityParams `form:"adjustable_quantity" json:"adjustable_quantity,omitempty"`
	// The [Trial Offer](https://docs.stripe.com/api/product-catalog/trial-offer?api-version=2026-03-25.preview) to apply to this subscription item. One of `price`, `price_data` or `current_trial` is required.
	CurrentTrial *CheckoutSessionCreateItemSubscriptionItemCurrentTrialParams `form:"current_trial" json:"current_trial,omitempty"`
	// The ID of the [Price](https://docs.stripe.com/api/prices). One of `price`, `price_data` or `current_trial` is required.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price`, `price_data` or `current_trial` is required.
	PriceData *CheckoutSessionCreateItemSubscriptionItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// Quantity for this item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The [tax rates](https://docs.stripe.com/api/tax_rates) which apply to this line item.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
}

// Specifies an interval for how often to bill for any pending invoice items.
type CheckoutSessionCreateItemSubscriptionPendingInvoiceItemIntervalParams struct {
	// Specifies invoicing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between invoices. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Defines how the subscription should behave when the user's free trial ends.
type CheckoutSessionCreateItemSubscriptionTrialSettingsEndBehaviorParams struct {
	// Indicates how the subscription's billing cycle anchor is reset when a trial ends. Defaults to `now`.
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Indicates how the subscription should change when the trial ends if the user did not provide a payment method.
	MissingPaymentMethod *string `form:"missing_payment_method" json:"missing_payment_method"`
}

// Settings related to subscription trials.
type CheckoutSessionCreateItemSubscriptionTrialSettingsParams struct {
	// Defines how the subscription should behave when the user's free trial ends.
	EndBehavior *CheckoutSessionCreateItemSubscriptionTrialSettingsEndBehaviorParams `form:"end_behavior" json:"end_behavior"`
}

// Configuration for the subscription item.
type CheckoutSessionCreateItemSubscriptionParams struct {
	// A past timestamp to backdate the subscription's start date to.
	BackdateStartDate *int64 `form:"backdate_start_date" json:"backdate_start_date,omitempty"`
	// Configures when the subscription schedule's billing cycle anchors to a specific day of the week or month.
	BillingCycleAnchorConfig *CheckoutSessionCreateItemSubscriptionBillingCycleAnchorConfigParams `form:"billing_cycle_anchor_config" json:"billing_cycle_anchor_config,omitempty"`
	// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
	BillingMode *CheckoutSessionCreateItemSubscriptionBillingModeParams `form:"billing_mode" json:"billing_mode,omitempty"`
	// The subscription's description, meant to be displayable to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// The list of items for the subscription.
	Items []*CheckoutSessionCreateItemSubscriptionItemParams `form:"items" json:"items"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Specifies an interval for how often to bill for any pending invoice items.
	PendingInvoiceItemInterval *CheckoutSessionCreateItemSubscriptionPendingInvoiceItemIntervalParams `form:"pending_invoice_item_interval" json:"pending_invoice_item_interval,omitempty"`
	// Determines how to handle prorations resulting from the `billing_cycle_anchor`. If no value is passed, the default is `create_prorations`.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// Unix timestamp representing the end of the trial period the customer will get before being charged for the first time. Has to be at least 48 hours in the future.
	TrialEnd *int64 `form:"trial_end" json:"trial_end,omitempty"`
	// Integer representing the number of trial period days before the customer is charged for the first time. Has to be at least 1.
	TrialPeriodDays *int64 `form:"trial_period_days" json:"trial_period_days,omitempty"`
	// Settings related to subscription trials.
	TrialSettings *CheckoutSessionCreateItemSubscriptionTrialSettingsParams `form:"trial_settings" json:"trial_settings,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreateItemSubscriptionParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// A list of items the customer will purchase.
type CheckoutSessionCreateItemParams struct {
	// Configuration for the Metronome commit item.
	MetronomeCommit *CheckoutSessionCreateItemMetronomeCommitParams `form:"metronome_commit" json:"metronome_commit,omitempty"`
	// Configuration for the one-time price item.
	OneTimePrice *CheckoutSessionCreateItemOneTimePriceParams `form:"one_time_price" json:"one_time_price,omitempty"`
	// Configuration for the subscription item.
	Subscription *CheckoutSessionCreateItemSubscriptionParams `form:"subscription" json:"subscription,omitempty"`
	// The type of item.
	Type *string `form:"type" json:"type"`
}

// When set, provides configuration for this item's quantity to be adjusted by the customer during Checkout.
type CheckoutSessionCreateLineItemAdjustableQuantityParams struct {
	// Set to true if the quantity can be adjusted to any non-negative integer.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The maximum quantity the customer can purchase for the Checkout Session. By default this value is 99. You can specify a value up to 999999.
	Maximum *int64 `form:"maximum" json:"maximum,omitempty"`
	// The minimum quantity the customer must purchase for the Checkout Session. By default this value is 0.
	Minimum *int64 `form:"minimum" json:"minimum,omitempty"`
}

// Tax details for this product, including the [tax code](https://docs.stripe.com/tax/tax-codes) and an optional performance location.
type CheckoutSessionCreateLineItemPriceDataProductDataTaxDetailsParams struct {
	// A tax location ID. Depending on the [tax code](https://docs.stripe.com/tax/tax-codes), this is required, optional, or not supported.
	PerformanceLocation *string `form:"performance_location" json:"performance_location,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode     *string                                                                       `form:"tax_code" json:"tax_code,omitempty"`
	UnsetFields []CheckoutSessionCreateLineItemPriceDataProductDataTaxDetailsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionCreateLineItemPriceDataProductDataTaxDetailsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreateLineItemPriceDataProductDataTaxDetailsParams.
type CheckoutSessionCreateLineItemPriceDataProductDataTaxDetailsParamsUnsetField string

const (
	CheckoutSessionCreateLineItemPriceDataProductDataTaxDetailsParamsUnsetFieldTaxCode CheckoutSessionCreateLineItemPriceDataProductDataTaxDetailsParamsUnsetField = "tax_code"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreateLineItemPriceDataProductDataTaxDetailsParams) AddUnsetField(field CheckoutSessionCreateLineItemPriceDataProductDataTaxDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
type CheckoutSessionCreateLineItemPriceDataProductDataParams struct {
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
	TaxDetails *CheckoutSessionCreateLineItemPriceDataProductDataTaxDetailsParams `form:"tax_details" json:"tax_details,omitempty"`
	// A label that represents units of this product. When set, this will be included in customers' receipts, invoices, Checkout, and the customer portal.
	UnitLabel *string `form:"unit_label" json:"unit_label,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreateLineItemPriceDataProductDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The recurring components of a price such as `interval` and `interval_count`.
type CheckoutSessionCreateLineItemPriceDataRecurringParams struct {
	// Specifies billing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between subscription billings. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of three years interval allowed (3 years, 36 months, or 156 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline, for [dynamic pricing](https://docs.stripe.com/products-prices/how-products-and-prices-work#inline-pricing) when the amount isn't known ahead of time. One of `price` or `price_data` is required when creating a new line item.
type CheckoutSessionCreateLineItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to. One of `product` or `product_data` is required.
	Product *string `form:"product" json:"product,omitempty"`
	// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
	ProductData *CheckoutSessionCreateLineItemPriceDataProductDataParams `form:"product_data" json:"product_data,omitempty"`
	// The recurring components of a price such as `interval` and `interval_count`.
	Recurring *CheckoutSessionCreateLineItemPriceDataRecurringParams `form:"recurring" json:"recurring,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-codes-tax-behavior#set-default-tax-behavior) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A non-negative integer in cents (or local equivalent) representing how much to charge. One of `unit_amount` or `unit_amount_decimal` is required.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// A list of items the customer is purchasing. Use this parameter to pass one-time or recurring [Prices](https://docs.stripe.com/api/prices). The parameter is required for `payment` and `subscription` mode.
//
// For `payment` mode, there is a maximum of 100 line items, however it is recommended to consolidate line items if there are more than a few dozen.
//
// For `subscription` mode, there is a maximum of 20 line items with recurring Prices and 20 line items with one-time Prices. Line items with one-time Prices will be on the initial invoice only.
type CheckoutSessionCreateLineItemParams struct {
	// When set, provides configuration for this item's quantity to be adjusted by the customer during Checkout.
	AdjustableQuantity *CheckoutSessionCreateLineItemAdjustableQuantityParams `form:"adjustable_quantity" json:"adjustable_quantity,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The ID of the [Price](https://docs.stripe.com/api/prices) or [Plan](https://docs.stripe.com/api/plans) object. One of `price` or `price_data` is required.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline, for [dynamic pricing](https://docs.stripe.com/products-prices/how-products-and-prices-work#inline-pricing) when the amount isn't known ahead of time. One of `price` or `price_data` is required when creating a new line item.
	PriceData *CheckoutSessionCreateLineItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// The quantity of the line item being purchased. Quantity should not be defined when `recurring.usage_type=metered`.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The [tax rates](https://docs.stripe.com/api/tax_rates) which apply to this line item.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreateLineItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Settings for Managed Payments for this Checkout Session and resulting [PaymentIntents](https://docs.stripe.com/api/payment_intents/object), [Invoices](https://docs.stripe.com/api/invoices/object), and [Subscriptions](https://docs.stripe.com/api/subscriptions/object).
type CheckoutSessionCreateManagedPaymentsParams struct {
	// Set to `true` to enable [Managed Payments](https://docs.stripe.com/payments/managed-payments), Stripe's merchant of record solution, for this session.
	Enabled *bool `form:"enabled" json:"enabled,omitempty"`
}

// Information used when sending conversions to an advertising platform.
type CheckoutSessionCreateMarketingAttributionAdConversionParams struct {
	// Whether the customer consented to sending conversion data to an advertising platform.
	ConsentCollected *bool `form:"consent_collected" json:"consent_collected"`
	// The URL of the web page where the customer converted.
	SourceURL *string `form:"source_url" json:"source_url,omitempty"`
	// The user agent of the browser where the customer converted.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Advertising attribution information for this Checkout Session. Up to 10 attributions are supported.
type CheckoutSessionCreateMarketingAttributionParams struct {
	// Information used when sending conversions to an advertising platform.
	AdConversion *CheckoutSessionCreateMarketingAttributionAdConversionParams `form:"ad_conversion" json:"ad_conversion,omitempty"`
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

// Controls settings applied for collecting the customer's business name on the session.
type CheckoutSessionCreateNameCollectionBusinessParams struct {
	// Enable business name collection on the Checkout Session. Defaults to `false`.
	Enabled *bool `form:"enabled" json:"enabled"`
	// Whether the customer is required to provide a business name before completing the Checkout Session. Defaults to `false`.
	Optional *bool `form:"optional" json:"optional,omitempty"`
}

// Controls settings applied for collecting the customer's individual name on the session.
type CheckoutSessionCreateNameCollectionIndividualParams struct {
	// Enable individual name collection on the Checkout Session. Defaults to `false`.
	Enabled *bool `form:"enabled" json:"enabled"`
	// Whether the customer is required to provide their name before completing the Checkout Session. Defaults to `false`.
	Optional *bool `form:"optional" json:"optional,omitempty"`
}

// Controls name collection settings for the session.
//
// You can configure Checkout to collect your customers' business names, individual names, or both. Each name field can be either required or optional.
//
// If a [Customer](https://docs.stripe.com/api/customers) is created or provided, the names can be saved to the Customer object as well.
type CheckoutSessionCreateNameCollectionParams struct {
	// Controls settings applied for collecting the customer's business name on the session.
	Business *CheckoutSessionCreateNameCollectionBusinessParams `form:"business" json:"business,omitempty"`
	// Controls settings applied for collecting the customer's individual name on the session.
	Individual *CheckoutSessionCreateNameCollectionIndividualParams `form:"individual" json:"individual,omitempty"`
}

// When set, provides configuration for the customer to adjust the quantity of the line item created when a customer chooses to add this optional item to their order.
type CheckoutSessionCreateOptionalItemAdjustableQuantityParams struct {
	// Set to true if the quantity can be adjusted to any non-negative integer.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The maximum quantity of this item the customer can purchase. By default this value is 99. You can specify a value up to 999999.
	Maximum *int64 `form:"maximum" json:"maximum,omitempty"`
	// The minimum quantity of this item the customer must purchase, if they choose to purchase it. Because this item is optional, the customer will always be able to remove it from their order, even if the `minimum` configured here is greater than 0. By default this value is 0.
	Minimum *int64 `form:"minimum" json:"minimum,omitempty"`
}

// A list of optional items the customer can add to their order at checkout. Use this parameter to pass one-time or recurring [Prices](https://docs.stripe.com/api/prices).
//
// There is a maximum of 10 optional items allowed on a Checkout Session, and the existing limits on the number of line items allowed on a Checkout Session apply to the combined number of line items and optional items.
//
// For `payment` mode, there is a maximum of 100 combined line items and optional items, however it is recommended to consolidate items if there are more than a few dozen.
//
// For `subscription` mode, there is a maximum of 20 line items and optional items with recurring Prices and 20 line items and optional items with one-time Prices.
//
// You can't set this parameter if `ui_mode` is `elements` or `form`.
type CheckoutSessionCreateOptionalItemParams struct {
	// When set, provides configuration for the customer to adjust the quantity of the line item created when a customer chooses to add this optional item to their order.
	AdjustableQuantity *CheckoutSessionCreateOptionalItemAdjustableQuantityParams `form:"adjustable_quantity" json:"adjustable_quantity,omitempty"`
	// The ID of the [Price](https://docs.stripe.com/api/prices) or [Plan](https://docs.stripe.com/api/plans) object.
	Price *string `form:"price" json:"price"`
	// The initial quantity of the line item created when a customer chooses to add this optional item to their order.
	Quantity *int64 `form:"quantity" json:"quantity"`
}

// The parameters used to automatically create a Transfer when the payment succeeds.
// For more information, see the PaymentIntents [use case for connected accounts](https://docs.stripe.com/payments/connected-accounts).
type CheckoutSessionCreatePaymentIntentDataTransferDataParams struct {
	// The amount that will be transferred automatically when a charge succeeds.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// If specified, successful charges will be attributed to the destination
	// account for tax reporting, and the funds from charges will be transferred
	// to the destination account. The ID of the resulting transfer will be
	// returned on the successful charge's `transfer` field.
	Destination *string `form:"destination" json:"destination"`
}

// A subset of parameters to be passed to PaymentIntent creation for Checkout Sessions in `payment` mode.
type CheckoutSessionCreatePaymentIntentDataParams struct {
	// The amount of the application fee (if any) that will be requested to be applied to the payment and transferred to the application owner's Stripe account. The amount of the application fee collected will be capped at the total amount captured. For more information, see the PaymentIntents [use case for connected accounts](https://docs.stripe.com/payments/connected-accounts).
	ApplicationFeeAmount *int64 `form:"application_fee_amount" json:"application_fee_amount,omitempty"`
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The Stripe account ID for which these funds are intended. For details,
	// see the PaymentIntents [use case for connected
	// accounts](https://docs.stripe.com/docs/payments/connected-accounts).
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// Email address that the receipt for the resulting payment will be sent to. If `receipt_email` is specified for a payment in live mode, a receipt will be sent regardless of your [email settings](https://dashboard.stripe.com/account/emails).
	ReceiptEmail *string `form:"receipt_email" json:"receipt_email,omitempty"`
	// Indicates that you intend to [make future payments](https://docs.stripe.com/payments/payment-intents#future-usage) with the payment method collected by this Checkout Session.
	//
	// When setting this to `on_session`, Checkout will show a notice to the customer that their payment details will be saved.
	//
	// When setting this to `off_session`, Checkout will show a notice to the customer that their payment details will be saved and used for future payments.
	//
	// If a Customer has been provided or Checkout creates a new Customer, Checkout will attach the payment method to the Customer.
	//
	// If Checkout does not create a Customer, the payment method is not attached to a Customer. To reuse the payment method, you can retrieve it from the Checkout Session's PaymentIntent.
	//
	// When processing card payments, Checkout also uses `setup_future_usage` to dynamically optimize your payment flow and comply with regional legislation and network rules, such as SCA.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Shipping information for this payment.
	Shipping *ShippingDetailsParams `form:"shipping" json:"shipping,omitempty"`
	// Text that appears on the customer's statement as the statement descriptor for a non-card charge. This value overrides the account's default statement descriptor. For information about requirements, including the 22-character limit, see [the Statement Descriptor docs](https://docs.stripe.com/get-started/account/statement-descriptors).
	//
	// Setting this value for a card charge returns an error. For card charges, set the [statement_descriptor_suffix](https://docs.stripe.com/get-started/account/statement-descriptors#dynamic) instead.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// Provides information about a card charge. Concatenated to the account's [statement descriptor prefix](https://docs.stripe.com/get-started/account/statement-descriptors#static) to form the complete statement descriptor that appears on the customer's statement.
	StatementDescriptorSuffix *string `form:"statement_descriptor_suffix" json:"statement_descriptor_suffix,omitempty"`
	// The parameters used to automatically create a Transfer when the payment succeeds.
	// For more information, see the PaymentIntents [use case for connected accounts](https://docs.stripe.com/payments/connected-accounts).
	TransferData *CheckoutSessionCreatePaymentIntentDataTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	// A string that identifies the resulting payment as part of a group. See the PaymentIntents [use case for connected accounts](https://docs.stripe.com/connect/separate-charges-and-transfers) for details.
	TransferGroup *string `form:"transfer_group" json:"transfer_group,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreatePaymentIntentDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// This parameter allows you to set some attributes on the payment method created during a Checkout session.
type CheckoutSessionCreatePaymentMethodDataParams struct {
	// Allow redisplay will be set on the payment method on confirmation and indicates whether this payment method can be shown again to the customer in a checkout flow. Only set this field if you wish to override the allow_redisplay value determined by Checkout.
	AllowRedisplay *string `form:"allow_redisplay" json:"allow_redisplay,omitempty"`
}

// Additional fields for Mandate creation
type CheckoutSessionCreatePaymentMethodOptionsACSSDebitMandateOptionsParams struct {
	// A URL for custom mandate text to render during confirmation step.
	// The URL will be rendered with additional GET parameters `payment_intent` and `payment_intent_client_secret` when confirming a Payment Intent,
	// or `setup_intent` and `setup_intent_client_secret` when confirming a Setup Intent.
	CustomMandateURL *string `form:"custom_mandate_url" json:"custom_mandate_url,omitempty"`
	// List of Stripe products where this mandate can be selected automatically. Only usable in `setup` mode.
	DefaultFor []*string `form:"default_for" json:"default_for,omitempty"`
	// Description of the mandate interval. Only required if 'payment_schedule' parameter is 'interval' or 'combined'.
	IntervalDescription *string `form:"interval_description" json:"interval_description,omitempty"`
	// Payment schedule for the mandate.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// Transaction type of the mandate.
	TransactionType *string                                                                            `form:"transaction_type" json:"transaction_type,omitempty"`
	UnsetFields     []CheckoutSessionCreatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionCreatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreatePaymentMethodOptionsACSSDebitMandateOptionsParams.
type CheckoutSessionCreatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField string

const (
	CheckoutSessionCreatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetFieldCustomMandateURL CheckoutSessionCreatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField = "custom_mandate_url"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreatePaymentMethodOptionsACSSDebitMandateOptionsParams) AddUnsetField(field CheckoutSessionCreatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// contains details about the ACSS Debit payment method options. You can't set this parameter if `ui_mode` is `elements`.
type CheckoutSessionCreatePaymentMethodOptionsACSSDebitParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies). This is only accepted for Checkout Sessions in `setup` mode.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Additional fields for Mandate creation
	MandateOptions *CheckoutSessionCreatePaymentMethodOptionsACSSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate *string `form:"target_date" json:"target_date,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// contains details about the Affirm payment method options.
type CheckoutSessionCreatePaymentMethodOptionsAffirmParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Afterpay Clearpay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsAfterpayClearpayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Alipay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsAlipayParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Alma payment method options.
type CheckoutSessionCreatePaymentMethodOptionsAlmaParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
}

// contains details about the AmazonPay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsAmazonPayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the AU Becs Debit payment method options.
type CheckoutSessionCreatePaymentMethodOptionsAUBECSDebitParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate *string `form:"target_date" json:"target_date,omitempty"`
}

// Additional fields for Mandate creation
type CheckoutSessionCreatePaymentMethodOptionsBACSDebitMandateOptionsParams struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'DDIC' or 'STRIPE'.
	ReferencePrefix *string                                                                            `form:"reference_prefix" json:"reference_prefix,omitempty"`
	UnsetFields     []CheckoutSessionCreatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionCreatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreatePaymentMethodOptionsBACSDebitMandateOptionsParams.
type CheckoutSessionCreatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField string

const (
	CheckoutSessionCreatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetFieldReferencePrefix CheckoutSessionCreatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField = "reference_prefix"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreatePaymentMethodOptionsBACSDebitMandateOptionsParams) AddUnsetField(field CheckoutSessionCreatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// contains details about the Bacs Debit payment method options.
type CheckoutSessionCreatePaymentMethodOptionsBACSDebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *CheckoutSessionCreatePaymentMethodOptionsBACSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate         *string `form:"target_date" json:"target_date,omitempty"`
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// contains details about the Bancontact payment method options.
type CheckoutSessionCreatePaymentMethodOptionsBancontactParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Billie payment method options.
type CheckoutSessionCreatePaymentMethodOptionsBillieParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
}

// Additional fields for mandate creation.
type CheckoutSessionCreatePaymentMethodOptionsBizumMandateOptionsParams struct{}

// contains details about the Bizum payment method options.
type CheckoutSessionCreatePaymentMethodOptionsBizumParams struct {
	// Additional fields for mandate creation.
	MandateOptions *CheckoutSessionCreatePaymentMethodOptionsBizumMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Additional fields for Mandate creation
type CheckoutSessionCreatePaymentMethodOptionsBLIKMandateOptionsParams struct {
	// Date when the mandate expires and no further payments will be charged. If not provided, the mandate will be set to be indefinite.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
}

// contains details about the BLIK payment method options.
type CheckoutSessionCreatePaymentMethodOptionsBLIKParams struct {
	// Additional fields for Mandate creation
	MandateOptions *CheckoutSessionCreatePaymentMethodOptionsBLIKMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string                                                         `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []CheckoutSessionCreatePaymentMethodOptionsBLIKParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionCreatePaymentMethodOptionsBLIKParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreatePaymentMethodOptionsBLIKParams.
type CheckoutSessionCreatePaymentMethodOptionsBLIKParamsUnsetField string

const (
	CheckoutSessionCreatePaymentMethodOptionsBLIKParamsUnsetFieldSetupFutureUsage CheckoutSessionCreatePaymentMethodOptionsBLIKParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreatePaymentMethodOptionsBLIKParams) AddUnsetField(field CheckoutSessionCreatePaymentMethodOptionsBLIKParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// contains details about the Boleto payment method options.
type CheckoutSessionCreatePaymentMethodOptionsBoletoParams struct {
	// The number of calendar days before a Boleto voucher expires. For example, if you create a Boleto voucher on Monday and you set expires_after_days to 2, the Boleto invoice will expire on Wednesday at 23:59 America/Sao_Paulo time.
	ExpiresAfterDays *int64 `form:"expires_after_days" json:"expires_after_days,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Installment options for card payments
type CheckoutSessionCreatePaymentMethodOptionsCardInstallmentsParams struct {
	// Setting to true enables installments for this Checkout Session.
	// Setting to false will prevent any installment plan from applying to a payment.
	Enabled *bool `form:"enabled" json:"enabled,omitempty"`
}

// Configuration options for setting up an eMandate for cards issued in India.
type CheckoutSessionCreatePaymentMethodOptionsCardMandateOptionsParams struct {
	// Maximum or fixed amount for future payments, specified in the Checkout Session's integration currency.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription. If not provided, the mandate will be active until canceled. If provided, end date should be after start date.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
	// Specifies payment frequency. One of `day`, `week`, `month`, `year`, or `sporadic`.
	Interval *string `form:"interval" json:"interval,omitempty"`
	// The number of intervals between payments. For example, `interval=month` and `interval_count=3` indicates one payment every three months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks). This parameter is optional when `interval=sporadic`.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
	// Unique identifier for the mandate or subscription.
	Reference *string `form:"reference" json:"reference,omitempty"`
	// Start date of the mandate or subscription. Start date should not be lesser than yesterday.
	StartDate *int64 `form:"start_date" json:"start_date,omitempty"`
	// Specifies the type of mandates supported. Possible values are `india`.
	SupportedTypes []*string `form:"supported_types" json:"supported_types,omitempty"`
}

// Restrictions to apply to the card payment method. For example, you can block specific card brands. You can't set this parameter if `ui_mode` is `elements`.
type CheckoutSessionCreatePaymentMethodOptionsCardRestrictionsParams struct {
	// The card brands to block. If a customer enters or selects a card belonging to a blocked brand, they can't complete the payment.
	BrandsBlocked []*string `form:"brands_blocked" json:"brands_blocked,omitempty"`
	// Card funding types to block for this Checkout Session. Supported values are `credit`, `debit`, and `prepaid`.
	FundingTypesBlocked []*string `form:"funding_types_blocked" json:"funding_types_blocked,omitempty"`
}

// contains details about the Card payment method options.
type CheckoutSessionCreatePaymentMethodOptionsCardParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Installment options for card payments
	Installments *CheckoutSessionCreatePaymentMethodOptionsCardInstallmentsParams `form:"installments" json:"installments,omitempty"`
	// Configuration options for setting up an eMandate for cards issued in India.
	MandateOptions *CheckoutSessionCreatePaymentMethodOptionsCardMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Request ability to [capture beyond the standard authorization validity window](https://docs.stripe.com/payments/extended-authorization) for this CheckoutSession.
	RequestDecrementalAuthorization *string `form:"request_decremental_authorization" json:"request_decremental_authorization,omitempty"`
	// Request ability to [capture beyond the standard authorization validity window](https://docs.stripe.com/payments/extended-authorization) for this CheckoutSession.
	RequestExtendedAuthorization *string `form:"request_extended_authorization" json:"request_extended_authorization,omitempty"`
	// Request ability to [increment the authorization](https://docs.stripe.com/payments/incremental-authorization) for this CheckoutSession.
	RequestIncrementalAuthorization *string `form:"request_incremental_authorization" json:"request_incremental_authorization,omitempty"`
	// Request ability to make [multiple captures](https://docs.stripe.com/payments/multicapture) for this CheckoutSession.
	RequestMulticapture *string `form:"request_multicapture" json:"request_multicapture,omitempty"`
	// Request ability to [overcapture](https://docs.stripe.com/payments/overcapture) for this CheckoutSession.
	RequestOvercapture *string `form:"request_overcapture" json:"request_overcapture,omitempty"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. If not provided, this value defaults to `automatic`. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure *string `form:"request_three_d_secure" json:"request_three_d_secure,omitempty"`
	// Restrictions to apply to the card payment method. For example, you can block specific card brands. You can't set this parameter if `ui_mode` is `elements`.
	Restrictions *CheckoutSessionCreatePaymentMethodOptionsCardRestrictionsParams `form:"restrictions" json:"restrictions,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Provides information about a card payment that customers see on their statements. Concatenated with the Kana prefix (shortened Kana descriptor) or Kana statement descriptor that's set on the account to form the complete statement descriptor. Maximum 22 characters. On card statements, the *concatenation* of both prefix and suffix (including separators) will appear truncated to 22 characters.
	StatementDescriptorSuffixKana *string `form:"statement_descriptor_suffix_kana" json:"statement_descriptor_suffix_kana,omitempty"`
	// Provides information about a card payment that customers see on their statements. Concatenated with the Kanji prefix (shortened Kanji descriptor) or Kanji statement descriptor that's set on the account to form the complete statement descriptor. Maximum 17 characters. On card statements, the *concatenation* of both prefix and suffix (including separators) will appear truncated to 17 characters.
	StatementDescriptorSuffixKanji *string `form:"statement_descriptor_suffix_kanji" json:"statement_descriptor_suffix_kanji,omitempty"`
}

// contains details about the Cashapp Pay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsCashAppParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Crypto payment method options.
type CheckoutSessionCreatePaymentMethodOptionsCryptoParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Configuration for eu_bank_transfer funding type.
type CheckoutSessionCreatePaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country *string `form:"country" json:"country"`
}

// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
type CheckoutSessionCreatePaymentMethodOptionsCustomerBalanceBankTransferParams struct {
	// Configuration for eu_bank_transfer funding type.
	EUBankTransfer *CheckoutSessionCreatePaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams `form:"eu_bank_transfer" json:"eu_bank_transfer,omitempty"`
	// List of address types that should be returned in the financial_addresses response. If not specified, all valid types will be returned.
	//
	// Permitted values include: `sort_code`, `zengin`, `iban`, or `spei`.
	RequestedAddressTypes []*string `form:"requested_address_types" json:"requested_address_types,omitempty"`
	// The list of bank transfer types that this PaymentIntent is allowed to use for funding.
	Type *string `form:"type" json:"type"`
}

// contains details about the Customer Balance payment method options.
type CheckoutSessionCreatePaymentMethodOptionsCustomerBalanceParams struct {
	// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
	BankTransfer *CheckoutSessionCreatePaymentMethodOptionsCustomerBalanceBankTransferParams `form:"bank_transfer" json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType *string `form:"funding_type" json:"funding_type,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the DemoPay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsDemoPayParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the EPS payment method options.
type CheckoutSessionCreatePaymentMethodOptionsEPSParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the FPX payment method options.
type CheckoutSessionCreatePaymentMethodOptionsFPXParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Giropay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsGiropayParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Grabpay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsGrabpayParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Ideal payment method options.
type CheckoutSessionCreatePaymentMethodOptionsIDEALParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Kakao Pay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsKakaoPayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Describes the upcoming charge for this subscription.
type CheckoutSessionCreatePaymentMethodOptionsKlarnaSubscriptionNextBillingParams struct {
	// The amount of the next charge for the subscription.
	Amount *int64 `form:"amount" json:"amount"`
	// The date of the next charge for the subscription in YYYY-MM-DD format.
	Date *string `form:"date" json:"date"`
}

// Subscription details if the Checkout Session sets up a future subscription.
type CheckoutSessionCreatePaymentMethodOptionsKlarnaSubscriptionParams struct {
	// Unit of time between subscription charges.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals (specified in the `interval` attribute) between subscription charges. For example, `interval=month` and `interval_count=3` charges every 3 months.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
	// Name for subscription.
	Name *string `form:"name" json:"name,omitempty"`
	// Describes the upcoming charge for this subscription.
	NextBilling *CheckoutSessionCreatePaymentMethodOptionsKlarnaSubscriptionNextBillingParams `form:"next_billing" json:"next_billing"`
	// A non-customer-facing reference to correlate subscription charges in the Klarna app. Use a value that persists across subscription charges.
	Reference *string `form:"reference" json:"reference"`
}

// contains details about the Klarna payment method options.
type CheckoutSessionCreatePaymentMethodOptionsKlarnaParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Subscription details if the Checkout Session sets up a future subscription.
	Subscriptions []*CheckoutSessionCreatePaymentMethodOptionsKlarnaSubscriptionParams `form:"subscriptions" json:"subscriptions,omitempty"`
	UnsetFields   []CheckoutSessionCreatePaymentMethodOptionsKlarnaParamsUnsetField    `form:"-" json:"-"`
}

// CheckoutSessionCreatePaymentMethodOptionsKlarnaParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreatePaymentMethodOptionsKlarnaParams.
type CheckoutSessionCreatePaymentMethodOptionsKlarnaParamsUnsetField string

const (
	CheckoutSessionCreatePaymentMethodOptionsKlarnaParamsUnsetFieldSubscriptions CheckoutSessionCreatePaymentMethodOptionsKlarnaParamsUnsetField = "subscriptions"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreatePaymentMethodOptionsKlarnaParams) AddUnsetField(field CheckoutSessionCreatePaymentMethodOptionsKlarnaParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// contains details about the Konbini payment method options.
type CheckoutSessionCreatePaymentMethodOptionsKonbiniParams struct {
	// The number of calendar days (between 1 and 60) after which Konbini payment instructions will expire. For example, if a PaymentIntent is confirmed with Konbini and `expires_after_days` set to 2 on Monday JST, the instructions will expire on Wednesday 23:59:59 JST. Defaults to 3 days.
	ExpiresAfterDays *int64 `form:"expires_after_days" json:"expires_after_days,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Korean card payment method options.
type CheckoutSessionCreatePaymentMethodOptionsKrCardParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Link payment method options (Link is also known as Onelink in the UK).
type CheckoutSessionCreatePaymentMethodOptionsLinkParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Mobilepay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsMobilepayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Multibanco payment method options.
type CheckoutSessionCreatePaymentMethodOptionsMultibancoParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Naver Pay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsNaverPayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the OXXO payment method options.
type CheckoutSessionCreatePaymentMethodOptionsOXXOParams struct {
	// The number of calendar days before an OXXO voucher expires. For example, if you create an OXXO voucher on Monday and you set expires_after_days to 2, the OXXO invoice will expire on Wednesday at 23:59 America/Mexico_City time.
	ExpiresAfterDays *int64 `form:"expires_after_days" json:"expires_after_days,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the P24 payment method options.
type CheckoutSessionCreatePaymentMethodOptionsP24Params struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Confirm that the payer has accepted the P24 terms and conditions.
	TOSShownAndAccepted *bool `form:"tos_shown_and_accepted" json:"tos_shown_and_accepted,omitempty"`
}

// contains details about the Pay By Bank payment method options.
type CheckoutSessionCreatePaymentMethodOptionsPayByBankParams struct{}

// contains details about the PAYCO payment method options.
type CheckoutSessionCreatePaymentMethodOptionsPaycoParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the PayNow payment method options.
type CheckoutSessionCreatePaymentMethodOptionsPayNowParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the PayPal payment method options.
type CheckoutSessionCreatePaymentMethodOptionsPaypalParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// [Preferred locale](https://docs.stripe.com/payments/paypal/supported-locales) of the PayPal checkout page that the customer is redirected to.
	PreferredLocale *string `form:"preferred_locale" json:"preferred_locale,omitempty"`
	// A reference of the PayPal transaction visible to customer which is mapped to PayPal's invoice ID. This must be a globally unique ID if you have configured in your PayPal settings to block multiple payments per invoice ID.
	Reference *string `form:"reference" json:"reference,omitempty"`
	// A reference of the PayPal transaction visible to customer which is mapped to PayPal's invoice ID. This must be a globally unique ID if you have configured in your PayPal settings to block multiple payments per invoice ID.
	ReferenceID *string `form:"reference_id" json:"reference_id,omitempty"`
	// The risk correlation ID for an on-session payment using a saved PayPal payment method.
	RiskCorrelationID *string `form:"risk_correlation_id" json:"risk_correlation_id,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// The Stripe connected account IDs of the sellers on the platform for this transaction (optional). Only allowed when [separate charges and transfers](https://stripe.com/docs/connect/separate-charges-and-transfers) are used.
	Subsellers  []*string                                                         `form:"subsellers" json:"subsellers,omitempty"`
	UnsetFields []CheckoutSessionCreatePaymentMethodOptionsPaypalParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionCreatePaymentMethodOptionsPaypalParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreatePaymentMethodOptionsPaypalParams.
type CheckoutSessionCreatePaymentMethodOptionsPaypalParamsUnsetField string

const (
	CheckoutSessionCreatePaymentMethodOptionsPaypalParamsUnsetFieldCaptureMethod    CheckoutSessionCreatePaymentMethodOptionsPaypalParamsUnsetField = "capture_method"
	CheckoutSessionCreatePaymentMethodOptionsPaypalParamsUnsetFieldSetupFutureUsage CheckoutSessionCreatePaymentMethodOptionsPaypalParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreatePaymentMethodOptionsPaypalParams) AddUnsetField(field CheckoutSessionCreatePaymentMethodOptionsPaypalParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// contains details about the PayPay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsPaypayParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// The merchant's subscription identifier for this off-session charge.
	SubscriptionReference *string `form:"subscription_reference" json:"subscription_reference,omitempty"`
}

// Additional fields for Mandate creation
type CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParams struct {
	// Amount that will be collected. It is required when `amount_type` is `fixed`.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// The type of amount that will be collected. The amount charged must be exact or up to the value of `amount` param for `fixed` or `maximum` type respectively. Defaults to `maximum`.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// Date, in YYYY-MM-DD format, after which payments will not be collected. Defaults to no end date.
	EndDate *string `form:"end_date" json:"end_date,omitempty"`
	// The periodicity at which payments will be collected. Defaults to `adhoc`.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// The number of payments that will be made during a payment period. Defaults to 1 except for when `payment_schedule` is `adhoc`. In that case, it defaults to no limit.
	PaymentsPerPeriod *int64 `form:"payments_per_period" json:"payments_per_period,omitempty"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose *string `form:"purpose" json:"purpose,omitempty"`
	// Date, in YYYY-MM-DD format, from which payments will be collected. Defaults to confirmation time.
	StartDate   *string                                                                        `form:"start_date" json:"start_date,omitempty"`
	UnsetFields []CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParams.
type CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField string

const (
	CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldAmount            CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "amount"
	CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldAmountType        CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "amount_type"
	CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldEndDate           CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "end_date"
	CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldPaymentSchedule   CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "payment_schedule"
	CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldPaymentsPerPeriod CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "payments_per_period"
	CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldPurpose           CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "purpose"
	CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldStartDate         CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "start_date"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParams) AddUnsetField(field CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// contains details about the PayTo payment method options.
type CheckoutSessionCreatePaymentMethodOptionsPaytoParams struct {
	// Additional fields for Mandate creation
	MandateOptions *CheckoutSessionCreatePaymentMethodOptionsPaytoMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Additional fields for mandate creation.
type CheckoutSessionCreatePaymentMethodOptionsPixMandateOptionsParams struct {
	// Amount to be charged for future payments. Required when `amount_type=fixed`. If not provided for `amount_type=maximum`, defaults to 40000.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// Determines if the amount includes the IOF tax. Defaults to `never`.
	AmountIncludesIof *string `form:"amount_includes_iof" json:"amount_includes_iof,omitempty"`
	// Type of amount. Defaults to `maximum`.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Only `brl` is supported currently.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Date when the mandate expires and no further payments will be charged, in `YYYY-MM-DD`. If not provided, the mandate will be active until canceled. If provided, end date should be after start date.
	EndDate *string `form:"end_date" json:"end_date,omitempty"`
	// Schedule at which the future payments will be charged. Defaults to `monthly`.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// Subscription name displayed to buyers in their bank app. Defaults to the displayable business name.
	Reference *string `form:"reference" json:"reference,omitempty"`
	// Start date of the mandate, in `YYYY-MM-DD`. Start date should be at least 3 days in the future. Defaults to 3 days after the current date.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// contains details about the Pix payment method options.
type CheckoutSessionCreatePaymentMethodOptionsPixParams struct {
	// Determines if the amount includes the IOF tax. Defaults to `never`.
	AmountIncludesIof *string `form:"amount_includes_iof" json:"amount_includes_iof,omitempty"`
	// The number of seconds after PaymentIntent confirmation when the Pix expires (between 60 and 1209600, inclusive). If unspecified, defaults to 14400 seconds (4 hours).
	ExpiresAfterSeconds *int64 `form:"expires_after_seconds" json:"expires_after_seconds,omitempty"`
	// Additional fields for mandate creation.
	MandateOptions *CheckoutSessionCreatePaymentMethodOptionsPixMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the RevolutPay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsRevolutPayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Samsung Pay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsSamsungPayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Satispay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsSatispayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
}

// contains details about the Scalapay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsScalapayParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
}

// Additional fields for Mandate creation
type CheckoutSessionCreatePaymentMethodOptionsSEPADebitMandateOptionsParams struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'STRIPE'.
	ReferencePrefix *string                                                                            `form:"reference_prefix" json:"reference_prefix,omitempty"`
	UnsetFields     []CheckoutSessionCreatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionCreatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreatePaymentMethodOptionsSEPADebitMandateOptionsParams.
type CheckoutSessionCreatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField string

const (
	CheckoutSessionCreatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetFieldReferencePrefix CheckoutSessionCreatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField = "reference_prefix"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreatePaymentMethodOptionsSEPADebitMandateOptionsParams) AddUnsetField(field CheckoutSessionCreatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// contains details about the Sepa Debit payment method options.
type CheckoutSessionCreatePaymentMethodOptionsSEPADebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *CheckoutSessionCreatePaymentMethodOptionsSEPADebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate *string `form:"target_date" json:"target_date,omitempty"`
}

// contains details about the SeQura payment method options.
type CheckoutSessionCreatePaymentMethodOptionsSequraParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
}

// contains details about the Sofort payment method options.
type CheckoutSessionCreatePaymentMethodOptionsSofortParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Stripe Balance payment method options.
type CheckoutSessionCreatePaymentMethodOptionsStripeBalanceParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Sunbit payment method options.
type CheckoutSessionCreatePaymentMethodOptionsSunbitParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// contains details about the Swish payment method options.
type CheckoutSessionCreatePaymentMethodOptionsSwishParams struct {
	// The order reference that will be displayed to customers in the Swish application. Defaults to the `id` of the Payment Intent.
	Reference *string `form:"reference" json:"reference,omitempty"`
}

// contains details about the TWINT payment method options.
type CheckoutSessionCreatePaymentMethodOptionsTWINTParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Additional fields for Mandate creation
type CheckoutSessionCreatePaymentMethodOptionsUpiMandateOptionsParams struct {
	// Amount to be charged for future payments.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
}

// contains details about the UPI payment method options.
type CheckoutSessionCreatePaymentMethodOptionsUpiParams struct {
	// Additional fields for Mandate creation
	MandateOptions   *CheckoutSessionCreatePaymentMethodOptionsUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	SetupFutureUsage *string                                                           `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []CheckoutSessionCreatePaymentMethodOptionsUpiParamsUnsetField    `form:"-" json:"-"`
}

// CheckoutSessionCreatePaymentMethodOptionsUpiParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreatePaymentMethodOptionsUpiParams.
type CheckoutSessionCreatePaymentMethodOptionsUpiParamsUnsetField string

const (
	CheckoutSessionCreatePaymentMethodOptionsUpiParamsUnsetFieldSetupFutureUsage CheckoutSessionCreatePaymentMethodOptionsUpiParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreatePaymentMethodOptionsUpiParams) AddUnsetField(field CheckoutSessionCreatePaymentMethodOptionsUpiParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Additional fields for Financial Connections Session creation
type CheckoutSessionCreatePaymentMethodOptionsUSBankAccountFinancialConnectionsParams struct {
	// The list of permissions to request. If this parameter is passed, the `payment_method` permission must be included. Valid permissions include: `balances`, `ownership`, `payment_method`, and `transactions`.
	Permissions []*string `form:"permissions" json:"permissions,omitempty"`
	// List of data features that you would like to retrieve upon account creation.
	Prefetch []*string `form:"prefetch" json:"prefetch,omitempty"`
}

// contains details about the Us Bank Account payment method options.
type CheckoutSessionCreatePaymentMethodOptionsUSBankAccountParams struct {
	// Additional fields for Financial Connections Session creation
	FinancialConnections *CheckoutSessionCreatePaymentMethodOptionsUSBankAccountFinancialConnectionsParams `form:"financial_connections" json:"financial_connections,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate *string `form:"target_date" json:"target_date,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// contains details about the WeChat Pay payment method options.
type CheckoutSessionCreatePaymentMethodOptionsWeChatPayParams struct {
	// The app ID registered with WeChat Pay. Only required when client is ios or android.
	AppID *string `form:"app_id" json:"app_id,omitempty"`
	// The client type that the end customer will pay from
	Client *string `form:"client" json:"client"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Payment-method-specific configuration.
type CheckoutSessionCreatePaymentMethodOptionsParams struct {
	// contains details about the ACSS Debit payment method options. You can't set this parameter if `ui_mode` is `elements`.
	ACSSDebit *CheckoutSessionCreatePaymentMethodOptionsACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// contains details about the Affirm payment method options.
	Affirm *CheckoutSessionCreatePaymentMethodOptionsAffirmParams `form:"affirm" json:"affirm,omitempty"`
	// contains details about the Afterpay Clearpay payment method options.
	AfterpayClearpay *CheckoutSessionCreatePaymentMethodOptionsAfterpayClearpayParams `form:"afterpay_clearpay" json:"afterpay_clearpay,omitempty"`
	// contains details about the Alipay payment method options.
	Alipay *CheckoutSessionCreatePaymentMethodOptionsAlipayParams `form:"alipay" json:"alipay,omitempty"`
	// contains details about the Alma payment method options.
	Alma *CheckoutSessionCreatePaymentMethodOptionsAlmaParams `form:"alma" json:"alma,omitempty"`
	// contains details about the AmazonPay payment method options.
	AmazonPay *CheckoutSessionCreatePaymentMethodOptionsAmazonPayParams `form:"amazon_pay" json:"amazon_pay,omitempty"`
	// contains details about the AU Becs Debit payment method options.
	AUBECSDebit *CheckoutSessionCreatePaymentMethodOptionsAUBECSDebitParams `form:"au_becs_debit" json:"au_becs_debit,omitempty"`
	// contains details about the Bacs Debit payment method options.
	BACSDebit *CheckoutSessionCreatePaymentMethodOptionsBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// contains details about the Bancontact payment method options.
	Bancontact *CheckoutSessionCreatePaymentMethodOptionsBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// contains details about the Billie payment method options.
	Billie *CheckoutSessionCreatePaymentMethodOptionsBillieParams `form:"billie" json:"billie,omitempty"`
	// contains details about the Bizum payment method options.
	Bizum *CheckoutSessionCreatePaymentMethodOptionsBizumParams `form:"bizum" json:"bizum,omitempty"`
	// contains details about the BLIK payment method options.
	BLIK *CheckoutSessionCreatePaymentMethodOptionsBLIKParams `form:"blik" json:"blik,omitempty"`
	// contains details about the Boleto payment method options.
	Boleto *CheckoutSessionCreatePaymentMethodOptionsBoletoParams `form:"boleto" json:"boleto,omitempty"`
	// contains details about the Card payment method options.
	Card *CheckoutSessionCreatePaymentMethodOptionsCardParams `form:"card" json:"card,omitempty"`
	// contains details about the Cashapp Pay payment method options.
	CashApp *CheckoutSessionCreatePaymentMethodOptionsCashAppParams `form:"cashapp" json:"cashapp,omitempty"`
	// contains details about the Crypto payment method options.
	Crypto *CheckoutSessionCreatePaymentMethodOptionsCryptoParams `form:"crypto" json:"crypto,omitempty"`
	// contains details about the Customer Balance payment method options.
	CustomerBalance *CheckoutSessionCreatePaymentMethodOptionsCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// contains details about the DemoPay payment method options.
	DemoPay *CheckoutSessionCreatePaymentMethodOptionsDemoPayParams `form:"demo_pay" json:"demo_pay,omitempty"`
	// contains details about the EPS payment method options.
	EPS *CheckoutSessionCreatePaymentMethodOptionsEPSParams `form:"eps" json:"eps,omitempty"`
	// contains details about the FPX payment method options.
	FPX *CheckoutSessionCreatePaymentMethodOptionsFPXParams `form:"fpx" json:"fpx,omitempty"`
	// contains details about the Giropay payment method options.
	Giropay *CheckoutSessionCreatePaymentMethodOptionsGiropayParams `form:"giropay" json:"giropay,omitempty"`
	// contains details about the Grabpay payment method options.
	Grabpay *CheckoutSessionCreatePaymentMethodOptionsGrabpayParams `form:"grabpay" json:"grabpay,omitempty"`
	// contains details about the Ideal payment method options.
	IDEAL *CheckoutSessionCreatePaymentMethodOptionsIDEALParams `form:"ideal" json:"ideal,omitempty"`
	// contains details about the Kakao Pay payment method options.
	KakaoPay *CheckoutSessionCreatePaymentMethodOptionsKakaoPayParams `form:"kakao_pay" json:"kakao_pay,omitempty"`
	// contains details about the Klarna payment method options.
	Klarna *CheckoutSessionCreatePaymentMethodOptionsKlarnaParams `form:"klarna" json:"klarna,omitempty"`
	// contains details about the Konbini payment method options.
	Konbini *CheckoutSessionCreatePaymentMethodOptionsKonbiniParams `form:"konbini" json:"konbini,omitempty"`
	// contains details about the Korean card payment method options.
	KrCard *CheckoutSessionCreatePaymentMethodOptionsKrCardParams `form:"kr_card" json:"kr_card,omitempty"`
	// contains details about the Link payment method options (Link is also known as Onelink in the UK).
	Link *CheckoutSessionCreatePaymentMethodOptionsLinkParams `form:"link" json:"link,omitempty"`
	// contains details about the Mobilepay payment method options.
	Mobilepay *CheckoutSessionCreatePaymentMethodOptionsMobilepayParams `form:"mobilepay" json:"mobilepay,omitempty"`
	// contains details about the Multibanco payment method options.
	Multibanco *CheckoutSessionCreatePaymentMethodOptionsMultibancoParams `form:"multibanco" json:"multibanco,omitempty"`
	// contains details about the Naver Pay payment method options.
	NaverPay *CheckoutSessionCreatePaymentMethodOptionsNaverPayParams `form:"naver_pay" json:"naver_pay,omitempty"`
	// contains details about the OXXO payment method options.
	OXXO *CheckoutSessionCreatePaymentMethodOptionsOXXOParams `form:"oxxo" json:"oxxo,omitempty"`
	// contains details about the P24 payment method options.
	P24 *CheckoutSessionCreatePaymentMethodOptionsP24Params `form:"p24" json:"p24,omitempty"`
	// contains details about the Pay By Bank payment method options.
	PayByBank *CheckoutSessionCreatePaymentMethodOptionsPayByBankParams `form:"pay_by_bank" json:"pay_by_bank,omitempty"`
	// contains details about the PAYCO payment method options.
	Payco *CheckoutSessionCreatePaymentMethodOptionsPaycoParams `form:"payco" json:"payco,omitempty"`
	// contains details about the PayNow payment method options.
	PayNow *CheckoutSessionCreatePaymentMethodOptionsPayNowParams `form:"paynow" json:"paynow,omitempty"`
	// contains details about the PayPal payment method options.
	Paypal *CheckoutSessionCreatePaymentMethodOptionsPaypalParams `form:"paypal" json:"paypal,omitempty"`
	// contains details about the PayPay payment method options.
	Paypay *CheckoutSessionCreatePaymentMethodOptionsPaypayParams `form:"paypay" json:"paypay,omitempty"`
	// contains details about the PayTo payment method options.
	Payto *CheckoutSessionCreatePaymentMethodOptionsPaytoParams `form:"payto" json:"payto,omitempty"`
	// contains details about the Pix payment method options.
	Pix *CheckoutSessionCreatePaymentMethodOptionsPixParams `form:"pix" json:"pix,omitempty"`
	// contains details about the RevolutPay payment method options.
	RevolutPay *CheckoutSessionCreatePaymentMethodOptionsRevolutPayParams `form:"revolut_pay" json:"revolut_pay,omitempty"`
	// contains details about the Samsung Pay payment method options.
	SamsungPay *CheckoutSessionCreatePaymentMethodOptionsSamsungPayParams `form:"samsung_pay" json:"samsung_pay,omitempty"`
	// contains details about the Satispay payment method options.
	Satispay *CheckoutSessionCreatePaymentMethodOptionsSatispayParams `form:"satispay" json:"satispay,omitempty"`
	// contains details about the Scalapay payment method options.
	Scalapay *CheckoutSessionCreatePaymentMethodOptionsScalapayParams `form:"scalapay" json:"scalapay,omitempty"`
	// contains details about the Sepa Debit payment method options.
	SEPADebit *CheckoutSessionCreatePaymentMethodOptionsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// contains details about the SeQura payment method options.
	Sequra *CheckoutSessionCreatePaymentMethodOptionsSequraParams `form:"sequra" json:"sequra,omitempty"`
	// contains details about the Sofort payment method options.
	Sofort *CheckoutSessionCreatePaymentMethodOptionsSofortParams `form:"sofort" json:"sofort,omitempty"`
	// contains details about the Stripe Balance payment method options.
	StripeBalance *CheckoutSessionCreatePaymentMethodOptionsStripeBalanceParams `form:"stripe_balance" json:"stripe_balance,omitempty"`
	// contains details about the Sunbit payment method options.
	Sunbit *CheckoutSessionCreatePaymentMethodOptionsSunbitParams `form:"sunbit" json:"sunbit,omitempty"`
	// contains details about the Swish payment method options.
	Swish *CheckoutSessionCreatePaymentMethodOptionsSwishParams `form:"swish" json:"swish,omitempty"`
	// contains details about the TWINT payment method options.
	TWINT *CheckoutSessionCreatePaymentMethodOptionsTWINTParams `form:"twint" json:"twint,omitempty"`
	// contains details about the UPI payment method options.
	Upi *CheckoutSessionCreatePaymentMethodOptionsUpiParams `form:"upi" json:"upi,omitempty"`
	// contains details about the Us Bank Account payment method options.
	USBankAccount *CheckoutSessionCreatePaymentMethodOptionsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// contains details about the WeChat Pay payment method options.
	WeChatPay *CheckoutSessionCreatePaymentMethodOptionsWeChatPayParams `form:"wechat_pay" json:"wechat_pay,omitempty"`
}

// Configures an application fee transferred to the application owner's Stripe account.
type CheckoutSessionCreatePaymentSettingsApplicationFeeDataParams struct {
	// The amount of the application fee, in the currency's smallest unit, to apply to the initial payment and transfer to the application owner's Stripe account. The application fee is capped at the total amount captured.
	InitialAmount *int64 `form:"initial_amount" json:"initial_amount,omitempty"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of each payment total that will be transferred to the application owner's Stripe account.
	PercentageDecimal *decimal.Decimal `form:"percentage_decimal" json:"percentage_decimal,omitempty"`
}

// Configures how much of each payment is transferred to the destination account. If omitted, the entire amount is transferred.
type CheckoutSessionCreatePaymentSettingsTransferDataTransferAmountParams struct {
	// The amount, in the currency's smallest unit, that will be transferred to the destination account when the initial payment succeeds.
	InitialAmount *int64 `form:"initial_amount" json:"initial_amount,omitempty"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of each payment total that will be transferred to the destination account.
	PercentageDecimal *decimal.Decimal `form:"percentage_decimal" json:"percentage_decimal,omitempty"`
}

// Configures automatic transfers to a connected account when payments succeed.
type CheckoutSessionCreatePaymentSettingsTransferDataParams struct {
	// If specified, successful charges will be attributed to the destination
	// account for tax reporting, and the funds from charges will be transferred
	// to the destination account. The ID of the resulting transfer will be
	// returned on the successful charge's `transfer` field.
	Destination *string `form:"destination" json:"destination"`
	// Configures how much of each payment is transferred to the destination account. If omitted, the entire amount is transferred.
	TransferAmount *CheckoutSessionCreatePaymentSettingsTransferDataTransferAmountParams `form:"transfer_amount" json:"transfer_amount,omitempty"`
}

// A subset of parameters to configure the payment for this Checkout Session.
type CheckoutSessionCreatePaymentSettingsParams struct {
	// Configures an application fee transferred to the application owner's Stripe account.
	ApplicationFeeData *CheckoutSessionCreatePaymentSettingsApplicationFeeDataParams `form:"application_fee_data" json:"application_fee_data,omitempty"`
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Indicates that you intend to [make future payments](https://docs.stripe.com/payments/payment-intents#future-usage) with the payment
	// method collected by this Checkout Session.
	//
	// When setting this to `on_session`, Checkout will show a notice to the
	// customer that their payment details will be saved.
	//
	// When setting this to `off_session`, Checkout will show a notice to the
	// customer that their payment details will be saved and used for future
	// payments.
	//
	// If a Customer has been provided or Checkout creates a new Customer,
	// Checkout will attach the payment method to the Customer.
	//
	// If Checkout does not create a Customer, the payment method is not attached
	// to a Customer. To reuse the payment method, you can retrieve it from the
	// Checkout Session's PaymentIntent.
	//
	// When processing card payments, Checkout also uses `setup_future_usage`
	// to dynamically optimize your payment flow and comply with regional
	// legislation and network rules, such as SCA.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Text that appears on the customer's statement as the statement descriptor for a non-card charge. This value overrides the account's default statement descriptor. For information about requirements, including the 22-character limit, see [the Statement Descriptor docs](https://docs.stripe.com/get-started/account/statement-descriptors).
	//
	// Setting this value for a card charge returns an error. For card charges, set the [statement_descriptor_suffix](https://docs.stripe.com/get-started/account/statement-descriptors#dynamic) instead.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// Configures automatic transfers to a connected account when payments succeed.
	TransferData *CheckoutSessionCreatePaymentSettingsTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	// A string that identifies the initial payment as part of a group.
	TransferGroup *string `form:"transfer_group" json:"transfer_group,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreatePaymentSettingsParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Permissions for updating the Checkout Session.
type CheckoutSessionCreatePermissionsUpdateParams struct {
	// Determines which entity is allowed to update the line items.
	//
	// Default is `client_only`. Stripe Checkout client will automatically update the line items. If set to `server_only`, only your server is allowed to update the line items.
	//
	// When set to `server_only`, you must add the onLineItemsChange event handler when initializing the Stripe Checkout client and manually update the line items from your server using the Stripe API.
	LineItems *string `form:"line_items" json:"line_items,omitempty"`
	// Determines which entity is allowed to update the shipping details.
	//
	// Default is `client_only`. Stripe Checkout client will automatically update the shipping details. If set to `server_only`, only your server is allowed to update the shipping details.
	//
	// This parameter is only supported when `ui_mode=elements`.
	ShippingDetails *string `form:"shipping_details" json:"shipping_details,omitempty"`
}

// This property is used to set up permissions for various actions (for example, update) on the CheckoutSession object. Can only be set when creating `embedded_page` or `elements` sessions.
//
// For specific permissions, please refer to their dedicated subsections, such as `permissions.update_shipping_details`.
type CheckoutSessionCreatePermissionsParams struct {
	// Permissions for updating the Checkout Session.
	Update *CheckoutSessionCreatePermissionsUpdateParams `form:"update" json:"update,omitempty"`
	// Determines which entity is allowed to update the discounts (coupons or promotion codes) that apply to this session.
	//
	// Default is `client_only`. Stripe Checkout client will automatically handle discount updates. If set to `server_only`, only your server is allowed to update discounts.
	UpdateDiscounts *string `form:"update_discounts" json:"update_discounts,omitempty"`
	// Determines which entity is allowed to update the line items.
	//
	// Default is `client_only`. Stripe Checkout client will automatically update the line items. If set to `server_only`, only your server is allowed to update the line items.
	//
	// When set to `server_only`, you must add the onLineItemsChange event handler when initializing the Stripe Checkout client and manually update the line items from your server using the Stripe API.
	UpdateLineItems *string `form:"update_line_items" json:"update_line_items,omitempty"`
	// Determines which entity is allowed to update the shipping details.
	//
	// Default is `client_only`. Stripe Checkout client will automatically update the shipping details. If set to `server_only`, only your server is allowed to update the shipping details.
	//
	// This parameter is only supported when `ui_mode=elements`.
	UpdateShippingDetails *string `form:"update_shipping_details" json:"update_shipping_details,omitempty"`
}

// Controls phone number collection settings for the session.
//
// We recommend that you review your privacy policy and check with your legal contacts
// before using this feature. Learn more about [collecting phone numbers with Checkout](https://docs.stripe.com/payments/checkout/phone-numbers).
type CheckoutSessionCreatePhoneNumberCollectionParams struct {
	// Set to `true` to enable phone number collection.
	//
	// Can only be set in `payment` and `subscription` mode.
	Enabled *bool `form:"enabled" json:"enabled"`
}

// Controls saved payment method settings for the session. Only available in `payment` and `subscription` mode.
type CheckoutSessionCreateSavedPaymentMethodOptionsParams struct {
	// Uses the `allow_redisplay` value of each saved payment method to filter the set presented to a returning customer. By default, only saved payment methods with 'allow_redisplay: ‘always' are shown in Checkout.
	AllowRedisplayFilters []*string `form:"allow_redisplay_filters" json:"allow_redisplay_filters,omitempty"`
	// The ID of a saved payment method to select when the Payment Element renders, for example `pm_1MqLiJLkdIwHu7ixUEgbFdYF`. Takes precedence over the customer's default payment method. If the ID doesn't match one of the payment methods the Element is displaying, the Element selects a payment method as it normally would and no error is returned. Preselecting a payment method never changes which payment methods the Element displays, and never modifies the payment method, the customer, or this session. The preselection is fixed once set. To preselect a different payment method, create a new session. An Element that's already on the page keeps its current selection.
	PaymentMethodPreselect *string `form:"payment_method_preselect" json:"payment_method_preselect,omitempty"`
	// Enable customers to choose if they wish to remove their saved payment methods. Disabled by default.
	PaymentMethodRemove *string `form:"payment_method_remove" json:"payment_method_remove,omitempty"`
	// Enable customers to choose if they wish to save their payment method for future use. Disabled by default.
	PaymentMethodSave *string `form:"payment_method_save" json:"payment_method_save,omitempty"`
}

// A subset of parameters to be passed to SetupIntent creation for Checkout Sessions in `setup` mode.
type CheckoutSessionCreateSetupIntentDataParams struct {
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The Stripe account for which the setup is intended.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreateSetupIntentDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// When set, provides configuration for Checkout to collect a shipping address from a customer.
type CheckoutSessionCreateShippingAddressCollectionParams struct {
	// An array of two-letter ISO country codes representing which countries Checkout should provide as options for
	// shipping locations.
	AllowedCountries []*string `form:"allowed_countries" json:"allowed_countries"`
}

// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
type CheckoutSessionCreateShippingOptionShippingRateDataDeliveryEstimateMaximumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The lower bound of the estimated range. If empty, represents no lower bound.
type CheckoutSessionCreateShippingOptionShippingRateDataDeliveryEstimateMinimumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
type CheckoutSessionCreateShippingOptionShippingRateDataDeliveryEstimateParams struct {
	// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
	Maximum *CheckoutSessionCreateShippingOptionShippingRateDataDeliveryEstimateMaximumParams `form:"maximum" json:"maximum,omitempty"`
	// The lower bound of the estimated range. If empty, represents no lower bound.
	Minimum *CheckoutSessionCreateShippingOptionShippingRateDataDeliveryEstimateMinimumParams `form:"minimum" json:"minimum,omitempty"`
}

// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
type CheckoutSessionCreateShippingOptionShippingRateDataFixedAmountCurrencyOptionsParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Specifies whether the rate is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
}

// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
type CheckoutSessionCreateShippingOptionShippingRateDataFixedAmountParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
	CurrencyOptions map[string]*CheckoutSessionCreateShippingOptionShippingRateDataFixedAmountCurrencyOptionsParams `form:"currency_options" json:"currency_options,omitempty"`
}

// Parameters to be passed to Shipping Rate creation for this shipping option.
type CheckoutSessionCreateShippingOptionShippingRateDataParams struct {
	// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DeliveryEstimate *CheckoutSessionCreateShippingOptionShippingRateDataDeliveryEstimateParams `form:"delivery_estimate" json:"delivery_estimate,omitempty"`
	// The name of the shipping rate, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DisplayName *string `form:"display_name" json:"display_name"`
	// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
	FixedAmount *CheckoutSessionCreateShippingOptionShippingRateDataFixedAmountParams `form:"fixed_amount" json:"fixed_amount,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Specifies whether the rate is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID. The Shipping tax code is `txcd_92010001`.
	TaxCode *string `form:"tax_code" json:"tax_code,omitempty"`
	// The type of calculation to use on the shipping rate.
	Type *string `form:"type" json:"type,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreateShippingOptionShippingRateDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The shipping rate options to apply to this Session. Up to a maximum of 5.
type CheckoutSessionCreateShippingOptionParams struct {
	// The ID of the Shipping Rate to use for this shipping option.
	ShippingRate *string `form:"shipping_rate" json:"shipping_rate,omitempty"`
	// Parameters to be passed to Shipping Rate creation for this shipping option.
	ShippingRateData *CheckoutSessionCreateShippingOptionShippingRateDataParams `form:"shipping_rate_data" json:"shipping_rate_data,omitempty"`
	// The tax rates that will be applied to this shipping option. This parameter is only supported for Checkout Sessions with `ui_mode` set to `form` or `elements`.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
}

// Configures when the subscription schedule's billing cycle anchors to a specific day of the week or month.
type CheckoutSessionCreateSubscriptionDataBillingCycleAnchorConfigParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configure behavior for flexible billing mode.
type CheckoutSessionCreateSubscriptionDataBillingModeFlexibleParams struct {
	// Controls how invoices and invoice items display proration amounts and discount amounts.
	ProrationDiscounts *string `form:"proration_discounts" json:"proration_discounts,omitempty"`
}

// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
type CheckoutSessionCreateSubscriptionDataBillingModeParams struct {
	// Configure behavior for flexible billing mode.
	Flexible *CheckoutSessionCreateSubscriptionDataBillingModeFlexibleParams `form:"flexible" json:"flexible,omitempty"`
	// Controls the calculation and orchestration of prorations and invoices for subscriptions. If no value is passed, the default is `flexible`.
	Type *string `form:"type" json:"type"`
}

// A list of up to 4 custom fields to be displayed on the invoice.
type CheckoutSessionCreateSubscriptionDataInvoiceSettingsCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type CheckoutSessionCreateSubscriptionDataInvoiceSettingsIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// All invoices will be billed using the specified settings.
type CheckoutSessionCreateSubscriptionDataInvoiceSettingsParams struct {
	// The account tax IDs associated with the subscription. Will be set on invoices generated by the subscription.
	AccountTaxIDs []*string `form:"account_tax_ids" json:"account_tax_ids,omitempty"`
	// A list of up to 4 custom fields to be displayed on the invoice.
	CustomFields []*CheckoutSessionCreateSubscriptionDataInvoiceSettingsCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Footer to be displayed on the invoice.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer      *CheckoutSessionCreateSubscriptionDataInvoiceSettingsIssuerParams      `form:"issuer" json:"issuer,omitempty"`
	UnsetFields []CheckoutSessionCreateSubscriptionDataInvoiceSettingsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionCreateSubscriptionDataInvoiceSettingsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionCreateSubscriptionDataInvoiceSettingsParams.
type CheckoutSessionCreateSubscriptionDataInvoiceSettingsParamsUnsetField string

const (
	CheckoutSessionCreateSubscriptionDataInvoiceSettingsParamsUnsetFieldAccountTaxIDs CheckoutSessionCreateSubscriptionDataInvoiceSettingsParamsUnsetField = "account_tax_ids"
	CheckoutSessionCreateSubscriptionDataInvoiceSettingsParamsUnsetFieldCustomFields  CheckoutSessionCreateSubscriptionDataInvoiceSettingsParamsUnsetField = "custom_fields"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionCreateSubscriptionDataInvoiceSettingsParams) AddUnsetField(field CheckoutSessionCreateSubscriptionDataInvoiceSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Specifies an interval for how often to bill for any pending invoice items. It is analogous to calling [Create an invoice](https://docs.stripe.com/api#create_invoice) for the given subscription at the specified interval.
type CheckoutSessionCreateSubscriptionDataPendingInvoiceItemIntervalParams struct {
	// Specifies invoicing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between invoices. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// If specified, the funds from the subscription's invoices will be transferred to the destination and the ID of the resulting transfers will be found on the resulting charges.
type CheckoutSessionCreateSubscriptionDataTransferDataParams struct {
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the destination account. By default, the entire amount is transferred to the destination.
	AmountPercent *float64 `form:"amount_percent" json:"amount_percent,omitempty"`
	// ID of an existing, connected Stripe account.
	Destination *string `form:"destination" json:"destination"`
}

// Defines how the subscription should behave when the user's free trial ends.
type CheckoutSessionCreateSubscriptionDataTrialSettingsEndBehaviorParams struct {
	// Indicates how the subscription's billing cycle anchor is reset when a trial ends. Defaults to `now`.
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Indicates how the subscription should change when the trial ends if the user did not provide a payment method.
	MissingPaymentMethod *string `form:"missing_payment_method" json:"missing_payment_method"`
}

// Settings related to subscription trials.
type CheckoutSessionCreateSubscriptionDataTrialSettingsParams struct {
	// Defines how the subscription should behave when the user's free trial ends.
	EndBehavior *CheckoutSessionCreateSubscriptionDataTrialSettingsEndBehaviorParams `form:"end_behavior" json:"end_behavior"`
}

// A subset of parameters to be passed to subscription creation for Checkout Sessions in `subscription` mode.
type CheckoutSessionCreateSubscriptionDataParams struct {
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the application owner's Stripe account. To use an application fee percent, the checkout session must be made on behalf of another account, using the `Stripe-Account` header or an OAuth key, or have `subscription_data.transfer_data.destination` set. For more information, see the application fees [documentation](https://docs.stripe.com/connect/subscriptions#collect-fees).
	ApplicationFeePercent *float64 `form:"application_fee_percent" json:"application_fee_percent,omitempty"`
	// A future timestamp to anchor the subscription's billing cycle for new subscriptions.
	BillingCycleAnchor *int64 `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Configures when the subscription schedule's billing cycle anchors to a specific day of the week or month.
	BillingCycleAnchorConfig *CheckoutSessionCreateSubscriptionDataBillingCycleAnchorConfigParams `form:"billing_cycle_anchor_config" json:"billing_cycle_anchor_config,omitempty"`
	// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
	BillingMode *CheckoutSessionCreateSubscriptionDataBillingModeParams `form:"billing_mode" json:"billing_mode,omitempty"`
	// The tax rates that will apply to any subscription item that does not have
	// `tax_rates` set. Invoices created will have their `default_tax_rates` populated
	// from the subscription.
	DefaultTaxRates []*string `form:"default_tax_rates" json:"default_tax_rates,omitempty"`
	// The subscription's description, meant to be displayable to the customer.
	// Use this field to optionally store an explanation of the subscription
	// for rendering in the [customer portal](https://docs.stripe.com/customer-management).
	Description *string `form:"description" json:"description,omitempty"`
	// All invoices will be billed using the specified settings.
	InvoiceSettings *CheckoutSessionCreateSubscriptionDataInvoiceSettingsParams `form:"invoice_settings" json:"invoice_settings,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The account on behalf of which to charge, for each of the subscription's invoices.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// Specifies an interval for how often to bill for any pending invoice items. It is analogous to calling [Create an invoice](https://docs.stripe.com/api#create_invoice) for the given subscription at the specified interval.
	PendingInvoiceItemInterval *CheckoutSessionCreateSubscriptionDataPendingInvoiceItemIntervalParams `form:"pending_invoice_item_interval" json:"pending_invoice_item_interval,omitempty"`
	// Determines how to handle prorations resulting from the `billing_cycle_anchor`. If no value is passed, the default is `create_prorations`.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// If specified, the funds from the subscription's invoices will be transferred to the destination and the ID of the resulting transfers will be found on the resulting charges.
	TransferData *CheckoutSessionCreateSubscriptionDataTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	// Unix timestamp representing the end of the trial period the customer will get before being charged for the first time. Has to be at least 48 hours in the future.
	TrialEnd *int64 `form:"trial_end" json:"trial_end,omitempty"`
	// Integer representing the number of trial period days before the customer is charged for the first time. Has to be at least 1.
	TrialPeriodDays *int64 `form:"trial_period_days" json:"trial_period_days,omitempty"`
	// Settings related to subscription trials.
	TrialSettings *CheckoutSessionCreateSubscriptionDataTrialSettingsParams `form:"trial_settings" json:"trial_settings,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreateSubscriptionDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Controls tax ID collection during checkout.
type CheckoutSessionCreateTaxIDCollectionParams struct {
	// Enable tax ID collection during checkout. Defaults to `false`.
	Enabled *bool `form:"enabled" json:"enabled"`
	// Describes whether a tax ID is required during checkout. Defaults to `never`. You can't set this parameter if `ui_mode` is `elements`.
	Required *string `form:"required" json:"required,omitempty"`
}

// contains details about the Link wallet options (Link is also known as Onelink in the UK).
type CheckoutSessionCreateWalletOptionsLinkParams struct {
	// Specifies whether Checkout should display Link as a payment option. By default, Checkout will display all the supported wallets that the Checkout Session was created with. This is the `auto` behavior, and it is the default choice.
	Display *string `form:"display" json:"display,omitempty"`
}

// Wallet-specific configuration.
type CheckoutSessionCreateWalletOptionsParams struct {
	// contains details about the Link wallet options (Link is also known as Onelink in the UK).
	Link *CheckoutSessionCreateWalletOptionsLinkParams `form:"link" json:"link,omitempty"`
}
type CheckoutSessionCreateCheckoutItemRateCardSubscriptionItemParams struct {
	Metadata        map[string]string `form:"metadata" json:"metadata,omitempty"`
	RateCard        *string           `form:"rate_card" json:"rate_card"`
	RateCardVersion *string           `form:"rate_card_version" json:"rate_card_version,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreateCheckoutItemRateCardSubscriptionItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

type CheckoutSessionCreateCheckoutItemPricingPlanSubscriptionItemComponentConfigurationsLicenseFeeComponentParams struct {
	Quantity *int64 `form:"quantity" json:"quantity"`
}
type CheckoutSessionCreateCheckoutItemPricingPlanSubscriptionItemComponentConfigurationsParams struct {
	LicenseFeeComponent *CheckoutSessionCreateCheckoutItemPricingPlanSubscriptionItemComponentConfigurationsLicenseFeeComponentParams `form:"license_fee_component" json:"license_fee_component,omitempty"`
	Type                *string                                                                                                       `form:"type" json:"type"`
}
type CheckoutSessionCreateCheckoutItemPricingPlanSubscriptionItemParams struct {
	ComponentConfigurations map[string]*CheckoutSessionCreateCheckoutItemPricingPlanSubscriptionItemComponentConfigurationsParams `form:"component_configurations" json:"component_configurations,omitempty"`
	Metadata                map[string]string                                                                                     `form:"metadata" json:"metadata,omitempty"`
	PricingPlan             *string                                                                                               `form:"pricing_plan" json:"pricing_plan"`
	PricingPlanVersion      *string                                                                                               `form:"pricing_plan_version" json:"pricing_plan_version,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreateCheckoutItemPricingPlanSubscriptionItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

type CheckoutSessionCreateCheckoutItemParams struct {
	PricingPlanSubscriptionItem *CheckoutSessionCreateCheckoutItemPricingPlanSubscriptionItemParams `form:"pricing_plan_subscription_item" json:"pricing_plan_subscription_item,omitempty"`
	RateCardSubscriptionItem    *CheckoutSessionCreateCheckoutItemRateCardSubscriptionItemParams    `form:"rate_card_subscription_item" json:"rate_card_subscription_item,omitempty"`
	Type                        *string                                                             `form:"type" json:"type"`
}

// Creates a Checkout Session object.
//
// Validate requests on your server and protect your application's Session-creation endpoint with access controls and limits on repeated creation. See [Protect your Session-creation endpoint](https://docs.stripe.com/payments/accept-a-payment?payment-ui=elements&api-integration=checkout#protect-session-creation).
type CheckoutSessionCreateParams struct {
	Params `form:"*"`
	// Settings for price localization with [Adaptive Pricing](https://docs.stripe.com/payments/checkout/adaptive-pricing).
	AdaptivePricing *CheckoutSessionCreateAdaptivePricingParams `form:"adaptive_pricing" json:"adaptive_pricing,omitempty"`
	// Configure actions after a Checkout Session has expired. You can't set this parameter if `ui_mode` is `elements` or `form`.
	AfterExpiration *CheckoutSessionCreateAfterExpirationParams `form:"after_expiration" json:"after_expiration,omitempty"`
	// A list of the types of payment methods (e.g., `card`) this Checkout Session can accept.
	//
	// Unlike `payment_method_types`, this acts as a filter on the dynamically computed set of
	// eligible payment methods rather than an explicit static list. Only payment methods that
	// are both dynamically eligible and present in this list will be offered to the customer.
	AllowedPaymentMethodTypes []*string `form:"allowed_payment_method_types" json:"allowed_payment_method_types,omitempty"`
	// Enables user redeemable promotion codes.
	AllowPromotionCodes *bool `form:"allow_promotion_codes" json:"allow_promotion_codes,omitempty"`
	// Determines whether the customer's attempt to pay must be manually approved.
	//
	// Default is `auto`, when the customer's attempt to pay is approved automatically with no action required on your server.
	//
	// When set to `manual`, you must approve the customer's attempt to pay by calling [approve](https://docs.stripe.com/api/checkout/sessions/approve) from your server.
	ApprovalMethod *string `form:"approval_method" json:"approval_method,omitempty"`
	// Settings for calculating and adding a pass-through fee (a convenience or service fee) to this session.
	AutomaticPassThroughFee *CheckoutSessionCreateAutomaticPassThroughFeeParams `form:"automatic_pass_through_fee" json:"automatic_pass_through_fee,omitempty"`
	// Settings for automatic surcharge calculation for this session.
	AutomaticSurcharge *CheckoutSessionCreateAutomaticSurchargeParams `form:"automatic_surcharge" json:"automatic_surcharge,omitempty"`
	// Settings for automatic tax lookup for this session and resulting payments, invoices, and subscriptions.
	AutomaticTax *CheckoutSessionCreateAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// Specify whether Checkout should collect the customer's billing address. Defaults to `auto`.
	BillingAddressCollection *string `form:"billing_address_collection" json:"billing_address_collection,omitempty"`
	// The branding settings for the Checkout Session. This parameter is not allowed if ui_mode is `elements`.
	BrandingSettings *CheckoutSessionCreateBrandingSettingsParams `form:"branding_settings" json:"branding_settings,omitempty"`
	// If set, Checkout displays a back button and customers will be directed to this URL if they decide to cancel payment and return to your website. This parameter is not allowed if ui_mode is `embedded_page` or `elements`.
	CancelURL     *string                                    `form:"cancel_url" json:"cancel_url,omitempty"`
	CheckoutItems []*CheckoutSessionCreateCheckoutItemParams `form:"checkout_items" json:"checkout_items,omitempty"`
	// A unique string to reference the Checkout Session. This can be a
	// customer ID, a cart ID, or similar, and can be used to reconcile the
	// session with your internal systems.
	ClientReferenceID *string `form:"client_reference_id" json:"client_reference_id,omitempty"`
	// Configure fields for the Checkout Session to gather active consent from customers.
	ConsentCollection *CheckoutSessionCreateConsentCollectionParams `form:"consent_collection" json:"consent_collection,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies). Required in `setup` mode when `allowed_payment_method_types` is not set.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// ID of an existing Customer, if one exists. In `payment` mode, the customer's most recently saved card
	// payment method will be used to prefill the email, name, card details, and billing address
	// on the Checkout page. In `subscription` mode, the customer's [default payment method](https://docs.stripe.com/api/customers/update#update_customer-invoice_settings-default_payment_method)
	// will be used if it's a card, otherwise the most recently saved card will be used. A valid billing address, billing name and billing email are required on the payment method for Checkout to prefill the customer's card details.
	//
	// If the Customer already has a valid [email](https://docs.stripe.com/api/customers/object#customer_object-email) set, the email will be prefilled and not editable in Checkout.
	// If the Customer does not have a valid `email`, Checkout will set the email entered during the session on the Customer.
	//
	// If blank for Checkout Sessions in `subscription` mode or with `customer_creation` set as `always` in `payment` mode, Checkout will create a new Customer object based on information provided during the payment flow.
	//
	// You can set [`payment_intent_data.setup_future_usage`](https://docs.stripe.com/api/checkout/sessions/create#create_checkout_session-payment_intent_data-setup_future_usage) to have Checkout automatically attach the payment method to the Customer you pass in for future reuse.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// ID of an existing Account, if one exists. Has the same behavior as `customer`.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// Configure whether a Checkout Session creates a [Customer](https://docs.stripe.com/api/customers) during Session confirmation.
	//
	// When a Customer is not created, you can still retrieve email, address, and other customer data entered in Checkout
	// with [customer_details](https://docs.stripe.com/api/checkout/sessions/object#checkout_session_object-customer_details).
	//
	// Sessions that don't create Customers instead are grouped by [guest customers](https://docs.stripe.com/payments/checkout/guest-customers)
	// in the Dashboard. Promotion codes limited to first time customers will return invalid for these Sessions.
	//
	// Can only be set in `payment` and `setup` mode.
	CustomerCreation *string `form:"customer_creation" json:"customer_creation,omitempty"`
	// If provided, this value will be used when the Customer object is created.
	// If not provided, customers will be asked to enter their email address.
	// Use this parameter to prefill customer data if you already have an email
	// on file. To access information about the customer once a session is
	// complete, use the `customer` field.
	CustomerEmail *string `form:"customer_email" json:"customer_email,omitempty"`
	// Controls what fields on Customer can be updated by the Checkout Session. Can only be provided when `customer` is provided.
	CustomerUpdate *CheckoutSessionCreateCustomerUpdateParams `form:"customer_update" json:"customer_update,omitempty"`
	// Collect additional information from your customer using custom fields. Up to 3 fields are supported. You can't set this parameter if `ui_mode` is `elements`.
	CustomFields []*CheckoutSessionCreateCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// Options keyed by custom payment method type IDs (e.g., `cpmt_123`). Each ID must belong to your account and be included in `custom_payment_method_types`. Only available in `payment` mode.
	CustomPaymentMethodOptions map[string]*CheckoutSessionCreateCustomPaymentMethodOptionsParams `form:"custom_payment_method_options" json:"custom_payment_method_options,omitempty"`
	// A list of custom payment methods (e.g., `cpmt_123`) this Checkout Session can accept.
	//
	// You can add custom payment methods to your account through the dashboard under Settings > Custom Payment Methods.
	//
	// Read more about custom payment methods in checkout in our [custom payment method types guide](https://docs.stripe.com/payments/payment-methods/custom-payment-methods).
	CustomPaymentMethodTypes []*string `form:"custom_payment_method_types" json:"custom_payment_method_types,omitempty"`
	// Display additional text for your customers using custom text. You can't set this parameter if `ui_mode` is `elements`.
	CustomText *CheckoutSessionCreateCustomTextParams `form:"custom_text" json:"custom_text,omitempty"`
	// The coupon or promotion code to apply to this Session. Currently, only up to one may be specified.
	Discounts []*CheckoutSessionCreateDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// A list of the types of payment methods (e.g., `card`) that should be excluded from this Checkout Session. This should only be used when payment methods for this Checkout Session are managed through the [Stripe Dashboard](https://dashboard.stripe.com/settings/payment_methods).
	ExcludedPaymentMethodTypes []*string `form:"excluded_payment_method_types" json:"excluded_payment_method_types,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The Epoch time in seconds at which the Checkout Session will expire. It can be anywhere from 30 minutes to 24 hours after Checkout Session creation. By default, this value is 24 hours from creation.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
	// The integration identifier for this Checkout Session. Multiple Checkout Sessions can have the same integration identifier.
	IntegrationIdentifier *string `form:"integration_identifier" json:"integration_identifier,omitempty"`
	// Generate a post-purchase Invoice for one-time payments.
	//
	// You can't use `invoice_creation` with manual capture. If you set `payment_intent_data.capture_method` to `manual`, omit `invoice_creation`.
	// For supported payment methods, [capture the Session's PaymentIntent](https://docs.stripe.com/api/payment_intents/capture) when its status is `requires_capture` and before the authorization expires.
	InvoiceCreation *CheckoutSessionCreateInvoiceCreationParams `form:"invoice_creation" json:"invoice_creation,omitempty"`
	// A list of items the customer will purchase.
	Items []*CheckoutSessionCreateItemParams `form:"items" json:"items,omitempty"`
	// A list of items the customer is purchasing. Use this parameter to pass one-time or recurring [Prices](https://docs.stripe.com/api/prices). The parameter is required for `payment` and `subscription` mode.
	//
	// For `payment` mode, there is a maximum of 100 line items, however it is recommended to consolidate line items if there are more than a few dozen.
	//
	// For `subscription` mode, there is a maximum of 20 line items with recurring Prices and 20 line items with one-time Prices. Line items with one-time Prices will be on the initial invoice only.
	LineItems []*CheckoutSessionCreateLineItemParams `form:"line_items" json:"line_items,omitempty"`
	// The IETF language tag of the locale Checkout is displayed in. If blank or `auto`, the browser's locale is used.
	Locale *string `form:"locale" json:"locale,omitempty"`
	// Settings for Managed Payments for this Checkout Session and resulting [PaymentIntents](https://docs.stripe.com/api/payment_intents/object), [Invoices](https://docs.stripe.com/api/invoices/object), and [Subscriptions](https://docs.stripe.com/api/subscriptions/object).
	ManagedPayments *CheckoutSessionCreateManagedPaymentsParams `form:"managed_payments" json:"managed_payments,omitempty"`
	// Advertising attribution information for this Checkout Session. Up to 10 attributions are supported.
	MarketingAttributions []*CheckoutSessionCreateMarketingAttributionParams `form:"marketing_attributions" json:"marketing_attributions,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The mode of the Checkout Session. Pass `subscription` if the Checkout Session includes at least one recurring item.
	Mode *string `form:"mode" json:"mode,omitempty"`
	// Controls name collection settings for the session.
	//
	// You can configure Checkout to collect your customers' business names, individual names, or both. Each name field can be either required or optional.
	//
	// If a [Customer](https://docs.stripe.com/api/customers) is created or provided, the names can be saved to the Customer object as well.
	NameCollection *CheckoutSessionCreateNameCollectionParams `form:"name_collection" json:"name_collection,omitempty"`
	// The account on behalf of which to charge. See the [Connect documentation](https://support.stripe.com/questions/sending-invoices-on-behalf-of-connected-accounts) for details.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// A list of optional items the customer can add to their order at checkout. Use this parameter to pass one-time or recurring [Prices](https://docs.stripe.com/api/prices).
	//
	// There is a maximum of 10 optional items allowed on a Checkout Session, and the existing limits on the number of line items allowed on a Checkout Session apply to the combined number of line items and optional items.
	//
	// For `payment` mode, there is a maximum of 100 combined line items and optional items, however it is recommended to consolidate items if there are more than a few dozen.
	//
	// For `subscription` mode, there is a maximum of 20 line items and optional items with recurring Prices and 20 line items and optional items with one-time Prices.
	//
	// You can't set this parameter if `ui_mode` is `elements` or `form`.
	OptionalItems []*CheckoutSessionCreateOptionalItemParams `form:"optional_items" json:"optional_items,omitempty"`
	// Where the user is coming from. This informs the optimizations that are applied to the session. You can't set this parameter if `ui_mode` is `elements`.
	OriginContext *string `form:"origin_context" json:"origin_context,omitempty"`
	// A subset of parameters to be passed to PaymentIntent creation for Checkout Sessions in `payment` mode.
	PaymentIntentData *CheckoutSessionCreatePaymentIntentDataParams `form:"payment_intent_data" json:"payment_intent_data,omitempty"`
	// Specify whether Checkout should collect a payment method. When set to `if_required`, Checkout will not collect a payment method when the total due for the session is 0.
	// This may occur if the Checkout Session includes a free trial or a discount.
	//
	// Can only be set in `subscription` mode. Defaults to `always`.
	//
	// If you'd like information on how to collect a payment method outside of Checkout, read the guide on configuring [subscriptions with a free trial](https://docs.stripe.com/payments/checkout/free-trials).
	PaymentMethodCollection *string `form:"payment_method_collection" json:"payment_method_collection,omitempty"`
	// The ID of the payment method configuration to use with this Checkout session.
	PaymentMethodConfiguration *string `form:"payment_method_configuration" json:"payment_method_configuration,omitempty"`
	// This parameter allows you to set some attributes on the payment method created during a Checkout session.
	PaymentMethodData *CheckoutSessionCreatePaymentMethodDataParams `form:"payment_method_data" json:"payment_method_data,omitempty"`
	// Payment-method-specific configuration.
	PaymentMethodOptions *CheckoutSessionCreatePaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// A subset of parameters to configure the payment for this Checkout Session.
	PaymentSettings *CheckoutSessionCreatePaymentSettingsParams `form:"payment_settings" json:"payment_settings,omitempty"`
	// This property is used to set up permissions for various actions (for example, update) on the CheckoutSession object. Can only be set when creating `embedded_page` or `elements` sessions.
	//
	// For specific permissions, please refer to their dedicated subsections, such as `permissions.update_shipping_details`.
	Permissions *CheckoutSessionCreatePermissionsParams `form:"permissions" json:"permissions,omitempty"`
	// Controls phone number collection settings for the session.
	//
	// We recommend that you review your privacy policy and check with your legal contacts
	// before using this feature. Learn more about [collecting phone numbers with Checkout](https://docs.stripe.com/payments/checkout/phone-numbers).
	PhoneNumberCollection *CheckoutSessionCreatePhoneNumberCollectionParams `form:"phone_number_collection" json:"phone_number_collection,omitempty"`
	// The ID of a pricing experiment assignment from resolve. The line item for the experiment's Product must use its `resolved_price`.
	PricingExperimentAssignment *string `form:"pricing_experiment_assignment" json:"pricing_experiment_assignment,omitempty"`
	// This parameter applies to `ui_mode: embedded_page`. Learn more about the [redirect behavior](https://docs.stripe.com/payments/checkout/custom-success-page?payment-ui=embedded-form) of embedded sessions. Defaults to `always`.
	RedirectOnCompletion *string `form:"redirect_on_completion" json:"redirect_on_completion,omitempty"`
	// The URL to redirect your customer back to after they authenticate or cancel their payment on the
	// payment method's app or site. This parameter is required if `ui_mode` is `embedded_page` or `elements`
	// and redirect-based payment methods are enabled on the session.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
	// Controls saved payment method settings for the session. Only available in `payment` and `subscription` mode.
	SavedPaymentMethodOptions *CheckoutSessionCreateSavedPaymentMethodOptionsParams `form:"saved_payment_method_options" json:"saved_payment_method_options,omitempty"`
	// A subset of parameters to be passed to SetupIntent creation for Checkout Sessions in `setup` mode.
	SetupIntentData *CheckoutSessionCreateSetupIntentDataParams `form:"setup_intent_data" json:"setup_intent_data,omitempty"`
	// When set, provides configuration for Checkout to collect a shipping address from a customer.
	ShippingAddressCollection *CheckoutSessionCreateShippingAddressCollectionParams `form:"shipping_address_collection" json:"shipping_address_collection,omitempty"`
	// The shipping rate options to apply to this Session. Up to a maximum of 5.
	ShippingOptions []*CheckoutSessionCreateShippingOptionParams `form:"shipping_options" json:"shipping_options,omitempty"`
	// Describes the type of transaction being performed by Checkout in order
	// to customize relevant text on the page, such as the submit button.
	//  `submit_type` can only be specified on Checkout Sessions in
	// `payment` or `subscription` mode. If blank or `auto`, `pay` is used for
	// `payment` mode sessions and `subscribe` for `subscription` mode sessions.
	// You can't set this parameter if `ui_mode` is `elements`.
	SubmitType *string `form:"submit_type" json:"submit_type,omitempty"`
	// A subset of parameters to be passed to subscription creation for Checkout Sessions in `subscription` mode.
	SubscriptionData *CheckoutSessionCreateSubscriptionDataParams `form:"subscription_data" json:"subscription_data,omitempty"`
	// The URL to which Stripe should send customers when payment or setup
	// is complete.
	// This parameter is not allowed if ui_mode is `embedded_page` or `elements`. If you'd like to use
	// information from the successful Checkout Session on your page, read the
	// guide on [customizing your success page](https://docs.stripe.com/payments/checkout/custom-success-page).
	SuccessURL *string `form:"success_url" json:"success_url,omitempty"`
	// Controls tax ID collection during checkout.
	TaxIDCollection *CheckoutSessionCreateTaxIDCollectionParams `form:"tax_id_collection" json:"tax_id_collection,omitempty"`
	// The UI mode of the Session. Defaults to `hosted_page`.
	UIMode *string `form:"ui_mode" json:"ui_mode,omitempty"`
	// Wallet-specific configuration.
	WalletOptions *CheckoutSessionCreateWalletOptionsParams `form:"wallet_options" json:"wallet_options,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CheckoutSessionCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Retrieves a Checkout Session object.
type CheckoutSessionRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CheckoutSessionRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type CheckoutSessionUpdateAutomaticTaxLiabilityParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Settings for automatic tax lookup for this session and resulting payments, invoices, and subscriptions.
type CheckoutSessionUpdateAutomaticTaxParams struct {
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *CheckoutSessionUpdateAutomaticTaxLiabilityParams `form:"liability" json:"liability,omitempty"`
}

// The shipping details to apply to this Session.
type CheckoutSessionUpdateCollectedInformationShippingDetailsParams struct {
	// The address of the customer
	Address *AddressParams `form:"address" json:"address"`
	// The name of customer
	Name *string `form:"name" json:"name"`
}

// Information about the customer collected within the Checkout Session. Can only be set when updating `embedded_page` or `elements` sessions.
type CheckoutSessionUpdateCollectedInformationParams struct {
	// The shipping details to apply to this Session.
	ShippingDetails *CheckoutSessionUpdateCollectedInformationShippingDetailsParams `form:"shipping_details" json:"shipping_details,omitempty"`
}

// Data used to generate a new [Coupon](https://docs.stripe.com/api/coupon) object inline. One of `coupon` or `coupon_data` is required when updating discounts.
type CheckoutSessionUpdateDiscountCouponDataParams struct {
	// A positive integer representing the amount to subtract from an invoice total (required if `percent_off` is not passed).
	AmountOff *int64 `form:"amount_off" json:"amount_off,omitempty"`
	// Three-letter [ISO code for the currency](https://stripe.com/docs/currencies) of the `amount_off` parameter (required if `amount_off` is passed).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Specifies how long the discount will be in effect if used on a subscription. Defaults to `once`.
	Duration *string `form:"duration" json:"duration,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Name of the coupon displayed to customers on, for instance invoices, or receipts. By default the `id` is shown if `name` is not set.
	Name *string `form:"name" json:"name,omitempty"`
	// A positive float larger than 0, and smaller or equal to 100, that represents the discount the coupon will apply (required if `amount_off` is not passed).
	PercentOff  *float64                                                  `form:"percent_off" json:"percent_off,omitempty"`
	UnsetFields []CheckoutSessionUpdateDiscountCouponDataParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionUpdateDiscountCouponDataParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionUpdateDiscountCouponDataParams.
type CheckoutSessionUpdateDiscountCouponDataParamsUnsetField string

const (
	CheckoutSessionUpdateDiscountCouponDataParamsUnsetFieldMetadata CheckoutSessionUpdateDiscountCouponDataParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionUpdateDiscountCouponDataParams) AddUnsetField(field CheckoutSessionUpdateDiscountCouponDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionUpdateDiscountCouponDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// List of coupons and promotion codes attached to the Checkout Session.
type CheckoutSessionUpdateDiscountParams struct {
	// The ID of the [Coupon](https://docs.stripe.com/api/coupons) to apply to this Session. One of `coupon` or `coupon_data` is required when updating discounts.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// Data used to generate a new [Coupon](https://docs.stripe.com/api/coupon) object inline. One of `coupon` or `coupon_data` is required when updating discounts.
	CouponData *CheckoutSessionUpdateDiscountCouponDataParams `form:"coupon_data" json:"coupon_data,omitempty"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type CheckoutSessionUpdateInvoiceCreationInvoiceDataIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Parameters passed when creating invoices for payment-mode Checkout Sessions.
type CheckoutSessionUpdateInvoiceCreationInvoiceDataParams struct {
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer *CheckoutSessionUpdateInvoiceCreationInvoiceDataIssuerParams `form:"issuer" json:"issuer,omitempty"`
}

// Generate a post-purchase Invoice for one-time payments.
type CheckoutSessionUpdateInvoiceCreationParams struct {
	// Parameters passed when creating invoices for payment-mode Checkout Sessions.
	InvoiceData *CheckoutSessionUpdateInvoiceCreationInvoiceDataParams `form:"invoice_data" json:"invoice_data,omitempty"`
}

// When set, provides configuration for this item's quantity to be adjusted by the customer during Checkout.
type CheckoutSessionUpdateLineItemAdjustableQuantityParams struct {
	// Set to true if the quantity can be adjusted to any positive integer. Setting to false will remove any previously specified constraints on quantity.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The maximum quantity the customer can purchase for the Checkout Session. By default this value is 99. You can specify a value up to 999999.
	Maximum *int64 `form:"maximum" json:"maximum,omitempty"`
	// The minimum quantity the customer must purchase for the Checkout Session. By default this value is 0.
	Minimum *int64 `form:"minimum" json:"minimum,omitempty"`
}

// Tax details for this product, including the [tax code](https://docs.stripe.com/tax/tax-codes) and an optional performance location.
type CheckoutSessionUpdateLineItemPriceDataProductDataTaxDetailsParams struct {
	// A tax location ID. Depending on the [tax code](https://docs.stripe.com/tax/tax-codes), this is required, optional, or not supported.
	PerformanceLocation *string `form:"performance_location" json:"performance_location,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode     *string                                                                       `form:"tax_code" json:"tax_code,omitempty"`
	UnsetFields []CheckoutSessionUpdateLineItemPriceDataProductDataTaxDetailsParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionUpdateLineItemPriceDataProductDataTaxDetailsParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionUpdateLineItemPriceDataProductDataTaxDetailsParams.
type CheckoutSessionUpdateLineItemPriceDataProductDataTaxDetailsParamsUnsetField string

const (
	CheckoutSessionUpdateLineItemPriceDataProductDataTaxDetailsParamsUnsetFieldTaxCode CheckoutSessionUpdateLineItemPriceDataProductDataTaxDetailsParamsUnsetField = "tax_code"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionUpdateLineItemPriceDataProductDataTaxDetailsParams) AddUnsetField(field CheckoutSessionUpdateLineItemPriceDataProductDataTaxDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
type CheckoutSessionUpdateLineItemPriceDataProductDataParams struct {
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
	TaxDetails *CheckoutSessionUpdateLineItemPriceDataProductDataTaxDetailsParams `form:"tax_details" json:"tax_details,omitempty"`
	// A label that represents units of this product. When set, this will be included in customers' receipts, invoices, Checkout, and the customer portal.
	UnitLabel *string `form:"unit_label" json:"unit_label,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionUpdateLineItemPriceDataProductDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The recurring components of a price such as `interval` and `interval_count`.
type CheckoutSessionUpdateLineItemPriceDataRecurringParams struct {
	// Specifies billing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between subscription billings. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of three years interval allowed (3 years, 36 months, or 156 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline, for [dynamic pricing](https://docs.stripe.com/products-prices/how-products-and-prices-work#inline-pricing) when the amount isn't known ahead of time. One of `price` or `price_data` is required when creating a new line item.
type CheckoutSessionUpdateLineItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to. One of `product` or `product_data` is required.
	Product *string `form:"product" json:"product,omitempty"`
	// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
	ProductData *CheckoutSessionUpdateLineItemPriceDataProductDataParams `form:"product_data" json:"product_data,omitempty"`
	// The recurring components of a price such as `interval` and `interval_count`.
	Recurring *CheckoutSessionUpdateLineItemPriceDataRecurringParams `form:"recurring" json:"recurring,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-codes-tax-behavior#set-default-tax-behavior) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A non-negative integer in cents (or local equivalent) representing how much to charge. One of `unit_amount` or `unit_amount_decimal` is required.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// A list of items the customer is purchasing.
//
// When updating line items, you must retransmit the entire array of line items.
//
// To retain an existing line item, specify its `id`.
//
// To update an existing line item, specify its `id` along with the new values of the fields to update.
//
// To add a new line item, specify one of `price` or `price_data` and `quantity`.
//
// To remove an existing line item, omit the line item's ID from the retransmitted array.
//
// To reorder a line item, specify it at the desired position in the retransmitted array.
type CheckoutSessionUpdateLineItemParams struct {
	// When set, provides configuration for this item's quantity to be adjusted by the customer during Checkout.
	AdjustableQuantity *CheckoutSessionUpdateLineItemAdjustableQuantityParams `form:"adjustable_quantity" json:"adjustable_quantity,omitempty"`
	// ID of an existing line item.
	ID *string `form:"id" json:"id,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The ID of the [Price](https://docs.stripe.com/api/prices). One of `price` or `price_data` is required when creating a new line item.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline, for [dynamic pricing](https://docs.stripe.com/products-prices/how-products-and-prices-work#inline-pricing) when the amount isn't known ahead of time. One of `price` or `price_data` is required when creating a new line item.
	PriceData *CheckoutSessionUpdateLineItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// The quantity of the line item being purchased. Quantity should not be defined when `recurring.usage_type=metered`.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The [tax rates](https://docs.stripe.com/api/tax_rates) which apply to this line item.
	TaxRates    []*string                                       `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []CheckoutSessionUpdateLineItemParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionUpdateLineItemParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionUpdateLineItemParams.
type CheckoutSessionUpdateLineItemParamsUnsetField string

const (
	CheckoutSessionUpdateLineItemParamsUnsetFieldMetadata CheckoutSessionUpdateLineItemParamsUnsetField = "metadata"
	CheckoutSessionUpdateLineItemParamsUnsetFieldTaxRates CheckoutSessionUpdateLineItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionUpdateLineItemParams) AddUnsetField(field CheckoutSessionUpdateLineItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionUpdateLineItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// A subset of parameters to apply to the PaymentIntent for Checkout Sessions in `payment` mode.
//
// You can only update these parameters when `ui_mode` is `elements` and while the session is active. If the PaymentIntent requires customer action or confirmation, updating these parameters abandons the current payment attempt and returns the PaymentIntent to `requires_payment_method`. You can't update these parameters after the PaymentIntent begins processing, requires capture, succeeds, or is canceled.
type CheckoutSessionUpdatePaymentIntentDataParams struct {
	// An arbitrary string attached to the object. Often useful for displaying to users. Pass an empty string to clear a previously configured value.
	Description *string `form:"description" json:"description,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Email address that the receipt for the resulting payment will be sent to. If `receipt_email` is specified for a payment in live mode, a receipt will be sent regardless of your [email settings](https://dashboard.stripe.com/account/emails). Pass an empty string to clear a previously configured recipient.
	ReceiptEmail *string `form:"receipt_email" json:"receipt_email,omitempty"`
	// Indicates that you intend to [make future payments](https://docs.stripe.com/payments/payment-intents#future-usage) with the payment method collected by this Checkout Session.
	//
	// When setting this to `on_session`, Checkout will show a notice to the customer that their payment details will be saved.
	//
	// When setting this to `off_session`, Checkout will show a notice to the customer that their payment details will be saved and used for future payments.
	//
	// If a Customer has been provided or Checkout creates a new Customer, Checkout will attach the payment method to the Customer.
	//
	// If Checkout does not create a Customer, the payment method is not attached to a Customer. To reuse the payment method, you can retrieve it from the Checkout Session's PaymentIntent.
	//
	// When processing card payments, Checkout also uses `setup_future_usage` to dynamically optimize your payment flow and comply with regional legislation and network rules, such as SCA.
	//
	// You must wrap any Checkout Session update that mutates `setup_future_usage` in [`runServerUpdate`](https://docs.stripe.com/js/custom_checkout/run_server_update) and await it before continuing with the payment.
	// Pass an empty string to remove a previously supplied configuration.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Text that appears on the customer's statement as the statement descriptor for a non-card charge. This value overrides the account's default statement descriptor. For information about requirements, including the 22-character limit, see [the Statement Descriptor docs](https://docs.stripe.com/get-started/account/statement-descriptors).
	//
	// Setting this value for a card charge returns an error. For card charges, set the [statement_descriptor_suffix](https://docs.stripe.com/get-started/account/statement-descriptors#dynamic) instead.
	//  Pass an empty string to clear a previously configured value.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// Provides information about a card charge. Concatenated to the account's [statement descriptor prefix](https://docs.stripe.com/get-started/account/statement-descriptors#static) to form the complete statement descriptor that appears on the customer's statement.
	//  Pass an empty string to clear a previously configured value.
	StatementDescriptorSuffix *string                                                  `form:"statement_descriptor_suffix" json:"statement_descriptor_suffix,omitempty"`
	UnsetFields               []CheckoutSessionUpdatePaymentIntentDataParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionUpdatePaymentIntentDataParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionUpdatePaymentIntentDataParams.
type CheckoutSessionUpdatePaymentIntentDataParamsUnsetField string

const (
	CheckoutSessionUpdatePaymentIntentDataParamsUnsetFieldDescription               CheckoutSessionUpdatePaymentIntentDataParamsUnsetField = "description"
	CheckoutSessionUpdatePaymentIntentDataParamsUnsetFieldMetadata                  CheckoutSessionUpdatePaymentIntentDataParamsUnsetField = "metadata"
	CheckoutSessionUpdatePaymentIntentDataParamsUnsetFieldReceiptEmail              CheckoutSessionUpdatePaymentIntentDataParamsUnsetField = "receipt_email"
	CheckoutSessionUpdatePaymentIntentDataParamsUnsetFieldSetupFutureUsage          CheckoutSessionUpdatePaymentIntentDataParamsUnsetField = "setup_future_usage"
	CheckoutSessionUpdatePaymentIntentDataParamsUnsetFieldStatementDescriptor       CheckoutSessionUpdatePaymentIntentDataParamsUnsetField = "statement_descriptor"
	CheckoutSessionUpdatePaymentIntentDataParamsUnsetFieldStatementDescriptorSuffix CheckoutSessionUpdatePaymentIntentDataParamsUnsetField = "statement_descriptor_suffix"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionUpdatePaymentIntentDataParams) AddUnsetField(field CheckoutSessionUpdatePaymentIntentDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionUpdatePaymentIntentDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
type CheckoutSessionUpdateShippingOptionShippingRateDataDeliveryEstimateMaximumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The lower bound of the estimated range. If empty, represents no lower bound.
type CheckoutSessionUpdateShippingOptionShippingRateDataDeliveryEstimateMinimumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
type CheckoutSessionUpdateShippingOptionShippingRateDataDeliveryEstimateParams struct {
	// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
	Maximum *CheckoutSessionUpdateShippingOptionShippingRateDataDeliveryEstimateMaximumParams `form:"maximum" json:"maximum,omitempty"`
	// The lower bound of the estimated range. If empty, represents no lower bound.
	Minimum *CheckoutSessionUpdateShippingOptionShippingRateDataDeliveryEstimateMinimumParams `form:"minimum" json:"minimum,omitempty"`
}

// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
type CheckoutSessionUpdateShippingOptionShippingRateDataFixedAmountCurrencyOptionsParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Specifies whether the rate is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
}

// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
type CheckoutSessionUpdateShippingOptionShippingRateDataFixedAmountParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
	CurrencyOptions map[string]*CheckoutSessionUpdateShippingOptionShippingRateDataFixedAmountCurrencyOptionsParams `form:"currency_options" json:"currency_options,omitempty"`
}

// Parameters to be passed to Shipping Rate creation for this shipping option.
type CheckoutSessionUpdateShippingOptionShippingRateDataParams struct {
	// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DeliveryEstimate *CheckoutSessionUpdateShippingOptionShippingRateDataDeliveryEstimateParams `form:"delivery_estimate" json:"delivery_estimate,omitempty"`
	// The name of the shipping rate, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DisplayName *string `form:"display_name" json:"display_name"`
	// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
	FixedAmount *CheckoutSessionUpdateShippingOptionShippingRateDataFixedAmountParams `form:"fixed_amount" json:"fixed_amount,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Specifies whether the rate is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID. The Shipping tax code is `txcd_92010001`.
	TaxCode *string `form:"tax_code" json:"tax_code,omitempty"`
	// The type of calculation to use on the shipping rate.
	Type *string `form:"type" json:"type,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionUpdateShippingOptionShippingRateDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The shipping rate options to apply to this Session. Up to a maximum of 5.
type CheckoutSessionUpdateShippingOptionParams struct {
	// The ID of the Shipping Rate to use for this shipping option.
	ShippingRate *string `form:"shipping_rate" json:"shipping_rate,omitempty"`
	// Parameters to be passed to Shipping Rate creation for this shipping option.
	ShippingRateData *CheckoutSessionUpdateShippingOptionShippingRateDataParams `form:"shipping_rate_data" json:"shipping_rate_data,omitempty"`
	// The tax rates that will be applied to this shipping option. This parameter is only supported for Checkout Sessions with `ui_mode` set to `form` or `elements`.
	TaxRates    []*string                                             `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []CheckoutSessionUpdateShippingOptionParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionUpdateShippingOptionParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionUpdateShippingOptionParams.
type CheckoutSessionUpdateShippingOptionParamsUnsetField string

const (
	CheckoutSessionUpdateShippingOptionParamsUnsetFieldTaxRates CheckoutSessionUpdateShippingOptionParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionUpdateShippingOptionParams) AddUnsetField(field CheckoutSessionUpdateShippingOptionParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type CheckoutSessionUpdateSubscriptionDataInvoiceSettingsIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// All invoices will be billed using the specified settings.
type CheckoutSessionUpdateSubscriptionDataInvoiceSettingsParams struct {
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer *CheckoutSessionUpdateSubscriptionDataInvoiceSettingsIssuerParams `form:"issuer" json:"issuer,omitempty"`
}

// Specifies an interval for how often to bill for any pending invoice items. It is analogous to calling [Create an invoice](https://docs.stripe.com/api#create_invoice) for the given subscription at the specified interval.
type CheckoutSessionUpdateSubscriptionDataPendingInvoiceItemIntervalParams struct {
	// Specifies invoicing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between invoices. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// A subset of parameters to be passed to subscription creation for Checkout Sessions in `subscription` mode.
type CheckoutSessionUpdateSubscriptionDataParams struct {
	// All invoices will be billed using the specified settings.
	InvoiceSettings *CheckoutSessionUpdateSubscriptionDataInvoiceSettingsParams `form:"invoice_settings" json:"invoice_settings,omitempty"`
	// Specifies an interval for how often to bill for any pending invoice items. It is analogous to calling [Create an invoice](https://docs.stripe.com/api#create_invoice) for the given subscription at the specified interval.
	PendingInvoiceItemInterval *CheckoutSessionUpdateSubscriptionDataPendingInvoiceItemIntervalParams `form:"pending_invoice_item_interval" json:"pending_invoice_item_interval,omitempty"`
	// Unix timestamp representing the end of the trial period the customer will get before being charged for the first time. Has to be at least 48 hours in the future.
	TrialEnd *int64 `form:"trial_end" json:"trial_end,omitempty"`
	// Integer representing the number of trial period days before the customer is charged for the first time. Has to be at least 1.
	TrialPeriodDays *int64                                                  `form:"trial_period_days" json:"trial_period_days,omitempty"`
	UnsetFields     []CheckoutSessionUpdateSubscriptionDataParamsUnsetField `form:"-" json:"-"`
}

// CheckoutSessionUpdateSubscriptionDataParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionUpdateSubscriptionDataParams.
type CheckoutSessionUpdateSubscriptionDataParamsUnsetField string

const (
	CheckoutSessionUpdateSubscriptionDataParamsUnsetFieldPendingInvoiceItemInterval CheckoutSessionUpdateSubscriptionDataParamsUnsetField = "pending_invoice_item_interval"
	CheckoutSessionUpdateSubscriptionDataParamsUnsetFieldTrialPeriodDays            CheckoutSessionUpdateSubscriptionDataParamsUnsetField = "trial_period_days"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionUpdateSubscriptionDataParams) AddUnsetField(field CheckoutSessionUpdateSubscriptionDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Updates a Checkout Session object.
//
// Related guide: [Dynamically update a Checkout Session](https://docs.stripe.com/payments/checkout/dynamic-updates)
type CheckoutSessionUpdateParams struct {
	Params `form:"*"`
	// Settings for automatic tax lookup for this session and resulting payments, invoices, and subscriptions.
	AutomaticTax *CheckoutSessionUpdateAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// Information about the customer collected within the Checkout Session. Can only be set when updating `embedded_page` or `elements` sessions.
	CollectedInformation *CheckoutSessionUpdateCollectedInformationParams `form:"collected_information" json:"collected_information,omitempty"`
	// List of coupons and promotion codes attached to the Checkout Session.
	Discounts []*CheckoutSessionUpdateDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Generate a post-purchase Invoice for one-time payments.
	InvoiceCreation *CheckoutSessionUpdateInvoiceCreationParams `form:"invoice_creation" json:"invoice_creation,omitempty"`
	// A list of items the customer is purchasing.
	//
	// When updating line items, you must retransmit the entire array of line items.
	//
	// To retain an existing line item, specify its `id`.
	//
	// To update an existing line item, specify its `id` along with the new values of the fields to update.
	//
	// To add a new line item, specify one of `price` or `price_data` and `quantity`.
	//
	// To remove an existing line item, omit the line item's ID from the retransmitted array.
	//
	// To reorder a line item, specify it at the desired position in the retransmitted array.
	LineItems []*CheckoutSessionUpdateLineItemParams `form:"line_items" json:"line_items,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// A subset of parameters to apply to the PaymentIntent for Checkout Sessions in `payment` mode.
	//
	// You can only update these parameters when `ui_mode` is `elements` and while the session is active. If the PaymentIntent requires customer action or confirmation, updating these parameters abandons the current payment attempt and returns the PaymentIntent to `requires_payment_method`. You can't update these parameters after the PaymentIntent begins processing, requires capture, succeeds, or is canceled.
	PaymentIntentData *CheckoutSessionUpdatePaymentIntentDataParams `form:"payment_intent_data" json:"payment_intent_data,omitempty"`
	// The shipping rate options to apply to this Session. Up to a maximum of 5.
	ShippingOptions []*CheckoutSessionUpdateShippingOptionParams `form:"shipping_options" json:"shipping_options,omitempty"`
	// A subset of parameters to be passed to subscription creation for Checkout Sessions in `subscription` mode.
	SubscriptionData *CheckoutSessionUpdateSubscriptionDataParams `form:"subscription_data" json:"subscription_data,omitempty"`
	UnsetFields      []CheckoutSessionUpdateParamsUnsetField      `form:"-" json:"-"`
}

// CheckoutSessionUpdateParamsUnsetField is the list of fields that can be cleared/unset on CheckoutSessionUpdateParams.
type CheckoutSessionUpdateParamsUnsetField string

const (
	CheckoutSessionUpdateParamsUnsetFieldDiscounts       CheckoutSessionUpdateParamsUnsetField = "discounts"
	CheckoutSessionUpdateParamsUnsetFieldMetadata        CheckoutSessionUpdateParamsUnsetField = "metadata"
	CheckoutSessionUpdateParamsUnsetFieldShippingOptions CheckoutSessionUpdateParamsUnsetField = "shipping_options"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CheckoutSessionUpdateParams) AddUnsetField(field CheckoutSessionUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *CheckoutSessionUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CheckoutSessionUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Settings for price localization with [Adaptive Pricing](https://docs.stripe.com/payments/checkout/adaptive-pricing).
type CheckoutSessionAdaptivePricing struct {
	// If enabled, Adaptive Pricing is available on [eligible sessions](https://docs.stripe.com/payments/currencies/localize-prices/adaptive-pricing?payment-ui=stripe-hosted#restrictions).
	Enabled bool `json:"enabled"`
}

// When set, configuration used to recover the Checkout Session on expiry.
type CheckoutSessionAfterExpirationRecovery struct {
	// Enables user redeemable promotion codes on the recovered Checkout Sessions. Defaults to `false`
	AllowPromotionCodes bool `json:"allow_promotion_codes"`
	// If `true`, a recovery url will be generated to recover this Checkout Session if it
	// expires before a transaction is completed. It will be attached to the
	// Checkout Session object upon expiration.
	Enabled bool `json:"enabled"`
	// The timestamp at which the recovery URL will expire.
	ExpiresAt int64 `json:"expires_at"`
	// URL that creates a new Checkout Session when clicked that is a copy of this expired Checkout Session
	URL string `json:"url"`
}

// When set, provides configuration for actions to take if this Checkout Session expires.
type CheckoutSessionAfterExpiration struct {
	// When set, configuration used to recover the Checkout Session on expiry.
	Recovery *CheckoutSessionAfterExpirationRecovery `json:"recovery"`
}
type CheckoutSessionAutomaticPassThroughFee struct {
	// Whether the fee is calculated on the amount due before or after tax.
	CalculationBasis CheckoutSessionAutomaticPassThroughFeeCalculationBasis `json:"calculation_basis"`
	// Indicates whether a pass-through fee is calculated and added to this session.
	Enabled bool `json:"enabled"`
	// The provider that performed this session's latest pass-through fee calculation.
	Provider string `json:"provider"`
	// The status of the most recent pass-through fee calculation for this session.
	Status CheckoutSessionAutomaticPassThroughFeeStatus `json:"status,omitempty"`
	// The type of fee calculated for this session.
	Type CheckoutSessionAutomaticPassThroughFeeType `json:"type"`
}
type CheckoutSessionAutomaticSurcharge struct {
	// Determines which amount serves as the basis for calculating the surcharge.
	CalculationBasis CheckoutSessionAutomaticSurchargeCalculationBasis `json:"calculation_basis"`
	// Indicates whether automatic surcharge is enabled for the session.
	Enabled bool `json:"enabled"`
	// The surcharge provider used for this session.
	Provider CheckoutSessionAutomaticSurchargeProvider `json:"provider,omitempty"`
	// The status of the most recent surcharge calculation for this session.
	Status CheckoutSessionAutomaticSurchargeStatus `json:"status,omitempty"`
	// Specifies whether the surcharge is considered inclusive or exclusive of taxes.
	TaxBehavior CheckoutSessionAutomaticSurchargeTaxBehavior `json:"tax_behavior"`
}

// Present when `source=tax_integration_configuration` and `automatic_tax[enabled]=false`.
type CheckoutSessionAutomaticTaxEnablementDetailsIntegrationConfigurationDisabledReason struct {
	// The parameter that prevented `automatic_tax` from being enabled (for example `line_items[][tax_rates]`).
	ConflictingField string `json:"conflicting_field"`
}

// How `automatic_tax` was set (`explicit`, `managed_payments`, or `tax_integration_configuration`) and why it may have been disabled.
type CheckoutSessionAutomaticTaxEnablementDetails struct {
	// Present when `source=tax_integration_configuration` and `automatic_tax[enabled]=false`.
	IntegrationConfigurationDisabledReason *CheckoutSessionAutomaticTaxEnablementDetailsIntegrationConfigurationDisabledReason `json:"integration_configuration_disabled_reason"`
	// How `automatic_tax` was set: `explicit`, `managed_payments`, or `tax_integration_configuration`.
	Source CheckoutSessionAutomaticTaxEnablementDetailsSource `json:"source"`
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type CheckoutSessionAutomaticTaxLiability struct {
	// The connected account being referenced when `type` is `account`.
	Account *Account `json:"account,omitempty"`
	// Type of the account referenced.
	Type CheckoutSessionAutomaticTaxLiabilityType `json:"type"`
}
type CheckoutSessionAutomaticTax struct {
	// Controls how much address information Checkout collects when automatic tax is enabled.
	AddressCollectionPrecision CheckoutSessionAutomaticTaxAddressCollectionPrecision `json:"address_collection_precision,omitempty"`
	// Indicates whether automatic tax is enabled for the session
	Enabled bool `json:"enabled"`
	// How `automatic_tax` was set (`explicit`, `managed_payments`, or `tax_integration_configuration`) and why it may have been disabled.
	EnablementDetails *CheckoutSessionAutomaticTaxEnablementDetails `json:"enablement_details,omitempty"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *CheckoutSessionAutomaticTaxLiability `json:"liability"`
	// The tax provider powering automatic tax.
	Provider string `json:"provider"`
	// The status of the most recent automated tax calculation for this session.
	Status CheckoutSessionAutomaticTaxStatus `json:"status"`
}

// The icon for the Checkout Session. You cannot set both `logo` and `icon`.
type CheckoutSessionBrandingSettingsIcon struct {
	// The ID of a [File upload](https://stripe.com/docs/api/files) representing the icon. Purpose must be `business_icon`. Required if `type` is `file` and disallowed otherwise.
	File string `json:"file,omitempty"`
	// The type of image for the icon. Must be one of `file` or `url`.
	Type CheckoutSessionBrandingSettingsIconType `json:"type"`
	// The URL of the image. Present when `type` is `url`.
	URL string `json:"url,omitempty"`
}

// The logo for the Checkout Session. You cannot set both `logo` and `icon`.
type CheckoutSessionBrandingSettingsLogo struct {
	// The ID of a [File upload](https://stripe.com/docs/api/files) representing the logo. Purpose must be `business_logo`. Required if `type` is `file` and disallowed otherwise.
	File string `json:"file,omitempty"`
	// The type of image for the logo. Must be one of `file` or `url`.
	Type CheckoutSessionBrandingSettingsLogoType `json:"type"`
	// The URL of the image. Present when `type` is `url`.
	URL string `json:"url,omitempty"`
}
type CheckoutSessionBrandingSettings struct {
	// A hex color value starting with `#` representing the background color for the Checkout Session.
	BackgroundColor string `json:"background_color"`
	// The border style for the Checkout Session. Must be one of `rounded`, `rectangular`, or `pill`.
	BorderStyle CheckoutSessionBrandingSettingsBorderStyle `json:"border_style"`
	// A hex color value starting with `#` representing the button color for the Checkout Session.
	ButtonColor string `json:"button_color"`
	// The display name shown on the Checkout Session.
	DisplayName string `json:"display_name"`
	// The font family for the Checkout Session. Must be one of the [supported font families](https://docs.stripe.com/payments/checkout/customization/appearance?payment-ui=stripe-hosted#font-compatibility).
	FontFamily string `json:"font_family"`
	// The icon for the Checkout Session. You cannot set both `logo` and `icon`.
	Icon *CheckoutSessionBrandingSettingsIcon `json:"icon"`
	// The logo for the Checkout Session. You cannot set both `logo` and `icon`.
	Logo *CheckoutSessionBrandingSettingsLogo `json:"logo"`
}

// Shipping information for this Checkout Session.
type CheckoutSessionCollectedInformationShippingDetails struct {
	Address *Address `json:"address"`
	// Customer name.
	Name string `json:"name"`
}

// Customer's tax id for this Checkout Session.
type CheckoutSessionCollectedInformationTaxID struct {
	// The type of the tax ID, one of `ad_nrt`, `ar_cuit`, `eu_vat`, `bo_tin`, `br_cnpj`, `br_cpf`, `cn_tin`, `co_nit`, `cr_tin`, `do_rcn`, `ec_ruc`, `eu_oss_vat`, `hr_oib`, `pe_ruc`, `ro_tin`, `rs_pib`, `sv_nit`, `uy_ruc`, `ve_rif`, `vn_tin`, `gb_vat`, `nz_gst`, `au_abn`, `au_arn`, `in_gst`, `no_vat`, `no_voec`, `za_vat`, `ch_vat`, `mx_rfc`, `sg_uen`, `ru_inn`, `ru_kpp`, `ca_bn`, `hk_br`, `es_cif`, `pl_nip`, `it_cf`, `fo_vat`, `gi_tin`, `py_ruc`, `tw_vat`, `th_vat`, `jp_cn`, `jp_rn`, `jp_trn`, `li_uid`, `li_vat`, `lk_vat`, `my_itn`, `us_ein`, `kr_brn`, `ca_qst`, `ca_gst_hst`, `ca_pst_bc`, `ca_pst_mb`, `ca_pst_sk`, `my_sst`, `sg_gst`, `ae_trn`, `cl_tin`, `sa_vat`, `id_npwp`, `my_frp`, `il_vat`, `ge_vat`, `ua_vat`, `is_vat`, `bg_uic`, `hu_tin`, `si_tin`, `ke_pin`, `tr_tin`, `eg_tin`, `ph_tin`, `al_tin`, `bh_vat`, `kz_bin`, `ng_tin`, `om_vat`, `de_stn`, `ch_uid`, `tz_vat`, `uz_vat`, `uz_tin`, `md_vat`, `ma_vat`, `by_tin`, `ao_tin`, `bs_tin`, `bb_tin`, `cd_nif`, `mr_nif`, `me_pib`, `zw_tin`, `ba_tin`, `gn_nif`, `mk_vat`, `sr_fin`, `sn_ninea`, `am_tin`, `np_pan`, `tj_tin`, `ug_tin`, `zm_tin`, `kh_tin`, `aw_tin`, `az_tin`, `bd_bin`, `au_acn`, `nz_bn`, `pt_nif`, `cz_dic`, `fr_siret`, `fr_siren`, `fr_spi`, `sm_coe`, `tt_vat`, `tt_bir`, `mu_vat`, `mz_nuit`, `au_wpn`, `md_cf`, `is_kt`, `bj_ifu`, `et_tin`, `kg_tin`, `la_tin`, `cm_niu`, `cv_nif`, `bf_ifu`, `ic_nif`, `gh_tin`, `bw_vat`, `ci_vat`, or `unknown`
	Type CheckoutSessionCollectedInformationTaxIDType `json:"type"`
	// The value of the tax ID.
	Value string `json:"value"`
}

// Information about the customer collected within the Checkout Session.
type CheckoutSessionCollectedInformation struct {
	// Customer's business name for this Checkout Session
	BusinessName string `json:"business_name"`
	// Customer's email for this Checkout Session
	Email string `json:"email,omitempty"`
	// Customer's individual name for this Checkout Session
	IndividualName string `json:"individual_name"`
	// The PaymentMethod used to complete this Checkout Session. This can be a newly collected or saved PaymentMethod. This field is null until the Session is complete.
	PaymentMethod *PaymentMethod `json:"payment_method,omitempty"`
	// Customer's phone number for this Checkout Session
	Phone string `json:"phone,omitempty"`
	// Shipping information for this Checkout Session.
	ShippingDetails *CheckoutSessionCollectedInformationShippingDetails `json:"shipping_details"`
	// Customer's tax id for this Checkout Session.
	TaxID *CheckoutSessionCollectedInformationTaxID `json:"tax_id,omitempty"`
}

// Results of `consent_collection` for this session.
type CheckoutSessionConsent struct {
	// If `opt_in`, the customer consents to receiving promotional communications
	// from the merchant about this Checkout Session.
	Promotions CheckoutSessionConsentPromotions `json:"promotions"`
	// If `accepted`, the customer in this Checkout Session has agreed to the merchant's terms of service.
	TermsOfService CheckoutSessionConsentTermsOfService `json:"terms_of_service"`
}

// If set to `hidden`, it will hide legal text related to the reuse of a payment method.
type CheckoutSessionConsentCollectionPaymentMethodReuseAgreement struct {
	// Determines the position and visibility of the payment method reuse agreement in the UI. When set to `auto`, Stripe's defaults will be used.
	//
	// When set to `hidden`, the payment method reuse agreement text will always be hidden in the UI.
	Position CheckoutSessionConsentCollectionPaymentMethodReuseAgreementPosition `json:"position"`
}

// When set, provides configuration for the Checkout Session to gather active consent from customers.
type CheckoutSessionConsentCollection struct {
	// If set to `hidden`, it will hide legal text related to the reuse of a payment method.
	PaymentMethodReuseAgreement *CheckoutSessionConsentCollectionPaymentMethodReuseAgreement `json:"payment_method_reuse_agreement"`
	// If set to `auto`, enables the collection of customer consent for promotional communications. The Checkout
	// Session will determine whether to display an option to opt into promotional communication
	// from the merchant depending on the customer's locale. Only available to US merchants and US customers.
	Promotions CheckoutSessionConsentCollectionPromotions `json:"promotions"`
	// If set to `required`, it requires customers to accept the terms of service before being able to pay.
	TermsOfService CheckoutSessionConsentCollectionTermsOfService `json:"terms_of_service"`
}

// Currency conversion details for [Adaptive Pricing](https://docs.stripe.com/payments/checkout/adaptive-pricing) sessions created before 2025-03-31.
type CheckoutSessionCurrencyConversion struct {
	// Total of all items in source currency before discounts or taxes are applied.
	AmountSubtotal int64 `json:"amount_subtotal"`
	// Total of all items in source currency after discounts and taxes are applied.
	AmountTotal int64 `json:"amount_total"`
	// Exchange rate used to convert source currency amounts to customer currency amounts
	FxRate decimal.Decimal `json:"fx_rate"`
	// Creation currency of the CheckoutSession before localization
	SourceCurrency Currency `json:"source_currency"`
}

// The customer's billing information, if provided.
type CheckoutSessionCurrentAttemptBillingDetails struct {
	Address *Address `json:"address"`
	// Customer name.
	Name string `json:"name"`
}
type CheckoutSessionCurrentAttemptPaymentMethodDetailsAUBECSDebit struct {
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two bank accounts are the same.
	Fingerprint string `json:"fingerprint"`
}
type CheckoutSessionCurrentAttemptPaymentMethodDetailsBACSDebit struct {
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two bank accounts are the same.
	Fingerprint string `json:"fingerprint"`
}
type CheckoutSessionCurrentAttemptPaymentMethodDetailsBoleto struct {
	// Uniquely identifies this particular boleto payment method. You can use this attribute to check whether two boleto payment methods are the same.
	Fingerprint string `json:"fingerprint"`
}

// If this Card is part of a card wallet, this contains the details of the card wallet.
type CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWallet struct {
	// The type of the wallet, one of `amex_express_checkout`, `apple_pay`, `google_pay`, `masterpass`, `samsung_pay`, `visa_checkout`, `meta_pay`, or `link`.
	Type CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWalletType `json:"type"`
}
type CheckoutSessionCurrentAttemptPaymentMethodDetailsCard struct {
	// The brand of the card, accounting for customer's brand choice on dual-branded cards.
	Brand string `json:"brand"`
	// Two-letter ISO code representing the country of the card. You could use this attribute to get a sense of the international breakdown of cards you've collected.
	Country string `json:"country"`
	// Two-digit number representing the card's expiration month.
	ExpMonth int64 `json:"exp_month"`
	// Four-digit number representing the card's expiration year.
	ExpYear int64 `json:"exp_year"`
	// Uniquely identifies this particular card number. You can use this attribute to check whether two customers who've signed up with you are using the same card number, for example. For payment methods that tokenize card information (Apple Pay, Google Pay), the tokenized number might be provided instead of the underlying card number.
	//
	// *As of May 1, 2021, card fingerprint in India for Connect changed to allow two fingerprints for the same card---one for India and one for the rest of the world.*
	Fingerprint string `json:"fingerprint"`
	// Card funding type. Can be `credit`, `debit`, `prepaid`, or `unknown`.
	Funding CheckoutSessionCurrentAttemptPaymentMethodDetailsCardFunding `json:"funding"`
	// Issuer identification number of the card. (For internal use only and not typically available in standard API requests.)
	IIN string `json:"iin,omitempty"`
	// The last four digits of the card.
	Last4 string `json:"last4"`
	// If this Card is part of a card wallet, this contains the details of the card wallet.
	Wallet *CheckoutSessionCurrentAttemptPaymentMethodDetailsCardWallet `json:"wallet"`
}
type CheckoutSessionCurrentAttemptPaymentMethodDetailsCustom struct {
	// ID of the Dashboard-only CustomPaymentMethodType. Not expandable.
	Type string `json:"type"`
}
type CheckoutSessionCurrentAttemptPaymentMethodDetailsLink struct {
	// Unique, encrypted bank account identifier.
	Fingerprint string `json:"fingerprint,omitempty"`
}
type CheckoutSessionCurrentAttemptPaymentMethodDetailsPix struct {
	// Uniquely identifies this particular Pix account. You can use this attribute to check whether two Pix accounts are the same.
	Fingerprint string `json:"fingerprint"`
}
type CheckoutSessionCurrentAttemptPaymentMethodDetailsSEPADebit struct {
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two bank accounts are the same.
	Fingerprint string `json:"fingerprint"`
}
type CheckoutSessionCurrentAttemptPaymentMethodDetailsUSBankAccount struct {
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two bank accounts are the same.
	Fingerprint string `json:"fingerprint"`
}

// Information about the payment method the customer is attempting to pay with. Relevant payment method information is provided when available. Some payment details are only available after the payment has completed and can't be returned in the manual approval flow.
type CheckoutSessionCurrentAttemptPaymentMethodDetails struct {
	// Indicates whether this payment method can be shown again to its customer in a checkout flow.
	AllowRedisplay CheckoutSessionCurrentAttemptPaymentMethodDetailsAllowRedisplay `json:"allow_redisplay"`
	AUBECSDebit    *CheckoutSessionCurrentAttemptPaymentMethodDetailsAUBECSDebit   `json:"au_becs_debit,omitempty"`
	BACSDebit      *CheckoutSessionCurrentAttemptPaymentMethodDetailsBACSDebit     `json:"bacs_debit,omitempty"`
	Boleto         *CheckoutSessionCurrentAttemptPaymentMethodDetailsBoleto        `json:"boleto,omitempty"`
	Card           *CheckoutSessionCurrentAttemptPaymentMethodDetailsCard          `json:"card,omitempty"`
	Custom         *CheckoutSessionCurrentAttemptPaymentMethodDetailsCustom        `json:"custom,omitempty"`
	Link           *CheckoutSessionCurrentAttemptPaymentMethodDetailsLink          `json:"link,omitempty"`
	Pix            *CheckoutSessionCurrentAttemptPaymentMethodDetailsPix           `json:"pix,omitempty"`
	SEPADebit      *CheckoutSessionCurrentAttemptPaymentMethodDetailsSEPADebit     `json:"sepa_debit,omitempty"`
	// The type of payment method the customer is attempting to pay with. An additional hash is included in the payment method details with a name matching this value. It contains additional information specific to the payment method type.
	Type          string                                                          `json:"type"`
	USBankAccount *CheckoutSessionCurrentAttemptPaymentMethodDetailsUSBankAccount `json:"us_bank_account,omitempty"`
}

// The customer's shipping information, if provided.
type CheckoutSessionCurrentAttemptShippingDetails struct {
	Address *Address `json:"address"`
	// Customer name.
	Name string `json:"name"`
}

// The customer's pending attempt to pay that requires your approval. Contains information about the customer and their payment details.
type CheckoutSessionCurrentAttempt struct {
	// The customer's billing information, if provided.
	BillingDetails *CheckoutSessionCurrentAttemptBillingDetails `json:"billing_details,omitempty"`
	// The customer's email.
	Email string `json:"email,omitempty"`
	// The attempt ID you will pass to the [Checkout Session approve](api/checkout/sessions/approve) endpoint to approve the attempt.
	ID string `json:"id"`
	// Information about the payment method the customer is attempting to pay with. Relevant payment method information is provided when available. Some payment details are only available after the payment has completed and can't be returned in the manual approval flow.
	PaymentMethodDetails *CheckoutSessionCurrentAttemptPaymentMethodDetails `json:"payment_method_details,omitempty"`
	// The customer's phone number.
	Phone string `json:"phone,omitempty"`
	// The customer's shipping information, if provided.
	ShippingDetails *CheckoutSessionCurrentAttemptShippingDetails `json:"shipping_details"`
}

// The options available for the customer to select. Up to 200 options allowed.
type CheckoutSessionCustomFieldDropdownOption struct {
	// The label for the option, displayed to the customer. Up to 100 characters.
	Label string `json:"label"`
	// The value for this option, not displayed to the customer, used by your integration to reconcile the option selected by the customer. Must be unique to this option, alphanumeric, and up to 100 characters.
	Value string `json:"value"`
}
type CheckoutSessionCustomFieldDropdown struct {
	// The value that pre-fills on the payment page.
	DefaultValue string `json:"default_value"`
	// The options available for the customer to select. Up to 200 options allowed.
	Options []*CheckoutSessionCustomFieldDropdownOption `json:"options"`
	// The option selected by the customer. This will be the `value` for the option.
	Value string `json:"value"`
}
type CheckoutSessionCustomFieldLabel struct {
	// Custom text for the label, displayed to the customer. Up to 100 characters.
	Custom string `json:"custom"`
	// The type of the label.
	Type CheckoutSessionCustomFieldLabelType `json:"type"`
}
type CheckoutSessionCustomFieldNumeric struct {
	// The value that pre-fills the field on the payment page.
	DefaultValue string `json:"default_value"`
	// The maximum character length constraint for the customer's input.
	MaximumLength int64 `json:"maximum_length"`
	// The minimum character length requirement for the customer's input.
	MinimumLength int64 `json:"minimum_length"`
	// The value entered by the customer, containing only digits.
	Value string `json:"value"`
}
type CheckoutSessionCustomFieldText struct {
	// The value that pre-fills the field on the payment page.
	DefaultValue string `json:"default_value"`
	// The maximum character length constraint for the customer's input.
	MaximumLength int64 `json:"maximum_length"`
	// The minimum character length requirement for the customer's input.
	MinimumLength int64 `json:"minimum_length"`
	// The value entered by the customer.
	Value string `json:"value"`
}

// Collect additional information from your customer using custom fields. Up to 3 fields are supported. You can't set this parameter if `ui_mode` is `elements`.
type CheckoutSessionCustomField struct {
	Dropdown *CheckoutSessionCustomFieldDropdown `json:"dropdown,omitempty"`
	// String of your choice that your integration can use to reconcile this field. Must be unique to this field, contain only ASCII letters, digits, underscores, or hyphens, and be up to 200 characters.
	Key     string                             `json:"key"`
	Label   *CheckoutSessionCustomFieldLabel   `json:"label"`
	Numeric *CheckoutSessionCustomFieldNumeric `json:"numeric,omitempty"`
	// Whether the customer is required to complete the field before completing the Checkout Session. Defaults to `false`.
	Optional bool                            `json:"optional"`
	Text     *CheckoutSessionCustomFieldText `json:"text,omitempty"`
	// The type of the field.
	Type CheckoutSessionCustomFieldType `json:"type"`
}

// Custom text that should be displayed after the payment confirmation button.
type CheckoutSessionCustomTextAfterSubmit struct {
	// Text can be up to 1200 characters in length.
	Message string `json:"message"`
}

// Custom text that should be displayed alongside shipping address collection.
type CheckoutSessionCustomTextShippingAddress struct {
	// Text can be up to 1200 characters in length.
	Message string `json:"message"`
}

// Custom text that should be displayed alongside the payment confirmation button.
type CheckoutSessionCustomTextSubmit struct {
	// Text can be up to 1200 characters in length.
	Message string `json:"message"`
}

// Custom text that should be displayed in place of the default terms of service agreement text.
type CheckoutSessionCustomTextTermsOfServiceAcceptance struct {
	// Text can be up to 1200 characters in length.
	Message string `json:"message"`
}
type CheckoutSessionCustomText struct {
	// Custom text that should be displayed after the payment confirmation button.
	AfterSubmit *CheckoutSessionCustomTextAfterSubmit `json:"after_submit"`
	// Custom text that should be displayed alongside shipping address collection.
	ShippingAddress *CheckoutSessionCustomTextShippingAddress `json:"shipping_address"`
	// Custom text that should be displayed alongside the payment confirmation button.
	Submit *CheckoutSessionCustomTextSubmit `json:"submit"`
	// Custom text that should be displayed in place of the default terms of service agreement text.
	TermsOfServiceAcceptance *CheckoutSessionCustomTextTermsOfServiceAcceptance `json:"terms_of_service_acceptance"`
}

// The customer's tax IDs after a completed Checkout Session.
type CheckoutSessionCustomerDetailsTaxID struct {
	// The type of the tax ID, one of `ad_nrt`, `ar_cuit`, `eu_vat`, `bo_tin`, `br_cnpj`, `br_cpf`, `cn_tin`, `co_nit`, `cr_tin`, `do_rcn`, `ec_ruc`, `eu_oss_vat`, `hr_oib`, `pe_ruc`, `ro_tin`, `rs_pib`, `sv_nit`, `uy_ruc`, `ve_rif`, `vn_tin`, `gb_vat`, `nz_gst`, `au_abn`, `au_arn`, `in_gst`, `no_vat`, `no_voec`, `za_vat`, `ch_vat`, `mx_rfc`, `sg_uen`, `ru_inn`, `ru_kpp`, `ca_bn`, `hk_br`, `es_cif`, `pl_nip`, `it_cf`, `fo_vat`, `gi_tin`, `py_ruc`, `tw_vat`, `th_vat`, `jp_cn`, `jp_rn`, `jp_trn`, `li_uid`, `li_vat`, `lk_vat`, `my_itn`, `us_ein`, `kr_brn`, `ca_qst`, `ca_gst_hst`, `ca_pst_bc`, `ca_pst_mb`, `ca_pst_sk`, `my_sst`, `sg_gst`, `ae_trn`, `cl_tin`, `sa_vat`, `id_npwp`, `my_frp`, `il_vat`, `ge_vat`, `ua_vat`, `is_vat`, `bg_uic`, `hu_tin`, `si_tin`, `ke_pin`, `tr_tin`, `eg_tin`, `ph_tin`, `al_tin`, `bh_vat`, `kz_bin`, `ng_tin`, `om_vat`, `de_stn`, `ch_uid`, `tz_vat`, `uz_vat`, `uz_tin`, `md_vat`, `ma_vat`, `by_tin`, `ao_tin`, `bs_tin`, `bb_tin`, `cd_nif`, `mr_nif`, `me_pib`, `zw_tin`, `ba_tin`, `gn_nif`, `mk_vat`, `sr_fin`, `sn_ninea`, `am_tin`, `np_pan`, `tj_tin`, `ug_tin`, `zm_tin`, `kh_tin`, `aw_tin`, `az_tin`, `bd_bin`, `au_acn`, `nz_bn`, `pt_nif`, `cz_dic`, `fr_siret`, `fr_siren`, `fr_spi`, `sm_coe`, `tt_vat`, `tt_bir`, `mu_vat`, `mz_nuit`, `au_wpn`, `md_cf`, `is_kt`, `bj_ifu`, `et_tin`, `kg_tin`, `la_tin`, `cm_niu`, `cv_nif`, `bf_ifu`, `ic_nif`, `gh_tin`, `bw_vat`, `ci_vat`, or `unknown`
	Type CheckoutSessionCustomerDetailsTaxIDType `json:"type"`
	// The value of the tax ID.
	Value string `json:"value"`
}

// The customer details including the customer's tax exempt status and the customer's tax IDs. Customer's address details are not present on Sessions in `setup` mode.
type CheckoutSessionCustomerDetails struct {
	// The customer's address after a completed Checkout Session. Note: This property is populated only for sessions on or after March 30, 2022.
	Address *Address `json:"address"`
	// The customer's business name after a completed Checkout Session.
	BusinessName string `json:"business_name"`
	// The email associated with the Customer, if one exists, on the Checkout Session after a completed Checkout Session or at time of session expiry.
	// Otherwise, if the customer has consented to promotional content, this value is the most recent valid email provided by the customer on the Checkout form.
	Email string `json:"email"`
	// The customer's individual name after a completed Checkout Session.
	IndividualName string `json:"individual_name"`
	// The customer's name after a completed Checkout Session. Note: This property is populated only for sessions on or after March 30, 2022.
	Name string `json:"name"`
	// The customer's phone number after a completed Checkout Session.
	Phone string `json:"phone"`
	// The customer's tax exempt status after a completed Checkout Session.
	TaxExempt CheckoutSessionCustomerDetailsTaxExempt `json:"tax_exempt"`
	// The customer's tax IDs after a completed Checkout Session.
	TaxIDs []*CheckoutSessionCustomerDetailsTaxID `json:"tax_ids"`
}

// List of coupons and promotion codes attached to the Checkout Session.
type CheckoutSessionDiscount struct {
	// Coupon attached to the Checkout Session.
	Coupon *Coupon `json:"coupon"`
	// Promotion code attached to the Checkout Session.
	PromotionCode *PromotionCode `json:"promotion_code"`
}

// Custom fields displayed on the invoice.
type CheckoutSessionInvoiceCreationInvoiceDataCustomField struct {
	// The name of the custom field.
	Name string `json:"name"`
	// The value of the custom field.
	Value string `json:"value"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type CheckoutSessionInvoiceCreationInvoiceDataIssuer struct {
	// The connected account being referenced when `type` is `account`.
	Account *Account `json:"account,omitempty"`
	// Type of the account referenced.
	Type CheckoutSessionInvoiceCreationInvoiceDataIssuerType `json:"type"`
}

// Options for invoice PDF rendering.
type CheckoutSessionInvoiceCreationInvoiceDataRenderingOptions struct {
	// How line-item prices and amounts will be displayed with respect to tax on invoice PDFs.
	AmountTaxDisplay string `json:"amount_tax_display"`
	// ID of the invoice rendering template to be used for the generated invoice.
	Template string `json:"template"`
	// The version of the invoice rendering template to be used for the generated invoice. If null, the latest version of the template will be used. Only available in unified mode.
	TemplateVersion int64 `json:"template_version,omitempty"`
}
type CheckoutSessionInvoiceCreationInvoiceData struct {
	// The account tax IDs associated with the invoice.
	AccountTaxIDs []*TaxID `json:"account_tax_ids"`
	// Custom fields displayed on the invoice.
	CustomFields []*CheckoutSessionInvoiceCreationInvoiceDataCustomField `json:"custom_fields"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description string `json:"description"`
	// Footer displayed on the invoice.
	Footer string `json:"footer"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer *CheckoutSessionInvoiceCreationInvoiceDataIssuer `json:"issuer"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// Options for invoice PDF rendering.
	RenderingOptions *CheckoutSessionInvoiceCreationInvoiceDataRenderingOptions `json:"rendering_options"`
}

// Details on the state of invoice creation for the Checkout Session.
type CheckoutSessionInvoiceCreation struct {
	// Indicates whether invoice creation is enabled for the Checkout Session.
	Enabled     bool                                       `json:"enabled"`
	InvoiceData *CheckoutSessionInvoiceCreationInvoiceData `json:"invoice_data"`
}

// When and how many credits become available.
type CheckoutSessionItemMetronomeCommitCommitAccessScheduleScheduleItem struct {
	// The access amount in credit_type_id units.
	Amount decimal.Decimal `json:"amount"`
	// Hour-aligned RFC 3339 timestamp in UTC at which access to the balance amount ends (exclusive).
	EndingBefore string `json:"ending_before"`
	// Hour-aligned RFC 3339 timestamp in UTC at which access to the balance amount starts (inclusive).
	StartingAt string `json:"starting_at"`
}

// Sets the balance amount and release schedule. Mutually exclusive with `commit_options`.
type CheckoutSessionItemMetronomeCommitCommitAccessSchedule struct {
	// The fixed price the buyer pays, in minor currency units.
	PriceAmount int64 `json:"price_amount"`
	// When and how many credits become available.
	ScheduleItems []*CheckoutSessionItemMetronomeCommitCommitAccessScheduleScheduleItem `json:"schedule_items"`
}

// Custom access amount configuration.
type CheckoutSessionItemMetronomeCommitCommitCommitOptionsCustomAmount struct {
	// Whether custom amount input is enabled.
	Enabled bool `json:"enabled"`
	// Maximum `access_amount` the customer can enter. `null` means the effective maximum is `999999999999999`.
	Maximum int64 `json:"maximum"`
	// Minimum `access_amount` the customer can enter. `null` means the effective minimum is `1`.
	Minimum int64 `json:"minimum"`
}

// Volume-based discount tiers.
type CheckoutSessionItemMetronomeCommitCommitCommitOptionsDiscountTier struct {
	// Percentage discount applied to the full access_amount.
	DiscountPercentage int64 `json:"discount_percentage"`
	// Upper bound (inclusive) in credit_type_id units. Null means unbounded.
	UpTo int64 `json:"up_to"`
}

// Access-amount presets for the buyer to choose from.
type CheckoutSessionItemMetronomeCommitCommitCommitOptionsOption struct {
	// The access amount for this option.
	AccessAmount int64 `json:"access_amount"`
	// Whether this option is pre-selected in the Checkout UI.
	DefaultOption bool `json:"default_option"`
}

// Customer selects the balance amount to purchase. Mutually exclusive with `access_schedule`.
type CheckoutSessionItemMetronomeCommitCommitCommitOptions struct {
	// Custom access amount configuration.
	CustomAmount *CheckoutSessionItemMetronomeCommitCommitCommitOptionsCustomAmount `json:"custom_amount"`
	// Volume-based discount tiers.
	DiscountTiers []*CheckoutSessionItemMetronomeCommitCommitCommitOptionsDiscountTier `json:"discount_tiers"`
	// When access for the purchased credits ends.
	EndingBefore string `json:"ending_before"`
	// Access-amount presets for the buyer to choose from.
	Options []*CheckoutSessionItemMetronomeCommitCommitCommitOptionsOption `json:"options"`
	// The selected access amount. It matches an `options[].access_amount` for a preset selection, but may be a custom value when `custom_amount` is enabled. New sessions initialize it from the option marked `default_option`, or from the first option when none is marked. It is not necessarily the item's monetary price; use `amount_details` for display and totals.
	SelectedAccessAmount int64 `json:"selected_access_amount"`
	// When access for the purchased credits starts.
	StartingAt string `json:"starting_at"`
}

// Usage filters that determine what draws down the commit. If `applicable_metronome_products`, `applicable_metronome_product_tags`, and `specifiers` are all absent, the commit applies to all products. See Metronome's [specifiers](https://docs.metronome.com/api-reference/contracts/edit-a-contract#body-add-commits-items-specifiers).
type CheckoutSessionItemMetronomeCommitCommitSpecifier struct {
	// Key-value pairs for presentation group filters.
	PresentationGroupValues map[string]string `json:"presentation_group_values"`
	// Key-value pairs for pricing group filters.
	PricingGroupValues map[string]string `json:"pricing_group_values"`
	// Metronome product ID to scope this specifier to.
	ProductID string `json:"product_id"`
	// Metronome product tags to scope this specifier to. Products must have all specified tags.
	ProductTags []string `json:"product_tags"`
}

// Tax details for the Stripe product created for this commit. If provided, `tax_code` is required.
type CheckoutSessionItemMetronomeCommitCommitTaxDetails struct {
	// Stripe [tax code](https://docs.stripe.com/tax/tax-codes) for this commit (for example, `txcd_10103000`).
	TaxCode string `json:"tax_code"`
}

// The list of commits for this Metronome contract.
type CheckoutSessionItemMetronomeCommitCommit struct {
	// Sets the balance amount and release schedule. Mutually exclusive with `commit_options`.
	AccessSchedule *CheckoutSessionItemMetronomeCommitCommitAccessSchedule `json:"access_schedule"`
	// Metronome product IDs this commit can be drawn down against. If `applicable_metronome_products`, `applicable_metronome_product_tags`, and `specifiers` are all absent, the commit applies to all products. See Metronome's [applicable_product_ids](https://docs.metronome.com/api-reference/contracts/edit-a-contract#body-add-commits-items-applicable-product-ids).
	ApplicableMetronomeProducts []string `json:"applicable_metronome_products"`
	// Metronome product tags this commit can be drawn down against. Products must have all specified tags. If `applicable_metronome_products`, `applicable_metronome_product_tags`, and `specifiers` are all absent, the commit applies to all products. See Metronome's [applicable_product_tags](https://docs.metronome.com/api-reference/contracts/edit-a-contract#body-add-commits-items-applicable-product-tags).
	ApplicableMetronomeProductTags []string `json:"applicable_metronome_product_tags"`
	// Customer selects the balance amount to purchase. Mutually exclusive with `access_schedule`.
	CommitOptions *CheckoutSessionItemMetronomeCommitCommitCommitOptions `json:"commit_options"`
	// The Metronome Custom Pricing Unit credit type ID for this commit. Null when the commit prices in fiat.
	CreditTypeID string `json:"credit_type_id"`
	// Key-value pairs forwarded to the Metronome commit's [custom_fields](https://docs.metronome.com/api-reference/contracts/edit-a-contract#body-add-commits-items-custom-fields).
	CustomFields map[string]string `json:"custom_fields"`
	// Free-form description. Forwarded to the Metronome commit's description.
	Description string `json:"description"`
	// The Metronome commit ID, populated after successful activation.
	MetronomeCommit string `json:"metronome_commit"`
	// The Metronome product ID for this commit.
	MetronomeProduct string `json:"metronome_product"`
	// Display name for the commit. Surfaced on the Metronome commit's name.
	Name string `json:"name"`
	// Priority for applying the commit. Lower priority values apply first. Forwarded to Metronome as-is.
	Priority decimal.Decimal `json:"priority"`
	// Specifies which rates are used to draw down the commit. Accepts `commit_rate`, `list_rate`, `COMMIT_RATE`, or `LIST_RATE`.
	RateType string `json:"rate_type"`
	// Fraction of unused balance that rolls over on a Metronome contract transition. Must be between `0` and `1`. Forwarded to Metronome as-is.
	RolloverFraction decimal.Decimal `json:"rollover_fraction"`
	// Usage filters that determine what draws down the commit. If `applicable_metronome_products`, `applicable_metronome_product_tags`, and `specifiers` are all absent, the commit applies to all products. See Metronome's [specifiers](https://docs.metronome.com/api-reference/contracts/edit-a-contract#body-add-commits-items-specifiers).
	Specifiers []*CheckoutSessionItemMetronomeCommitCommitSpecifier `json:"specifiers"`
	// Tax details for the Stripe product created for this commit. If provided, `tax_code` is required.
	TaxDetails *CheckoutSessionItemMetronomeCommitCommitTaxDetails `json:"tax_details"`
}
type CheckoutSessionItemMetronomeCommitPriceConfiguration struct {
	// The currency for this commit purchase, as an ISO 4217 lowercase string (for example, `usd`).
	Currency Currency `json:"currency"`
	// Specifies whether the price is considered inclusive or exclusive of taxes. When omitted and automatic tax is enabled, uses `tax_settings.defaults.tax_behavior`. If no default is set, the request returns an error.
	TaxBehavior CheckoutSessionItemMetronomeCommitPriceConfigurationTaxBehavior `json:"tax_behavior"`
}
type CheckoutSessionItemMetronomeCommit struct {
	// The list of commits for this Metronome contract.
	Commits []*CheckoutSessionItemMetronomeCommitCommit `json:"commits"`
	// The Metronome contract ID associated with this checkout item.
	MetronomeContract string `json:"metronome_contract"`
	// The Metronome customer ID associated with this checkout item, resolved during validation.
	MetronomeCustomer  string                                                `json:"metronome_customer"`
	PriceConfiguration *CheckoutSessionItemMetronomeCommitPriceConfiguration `json:"price_configuration"`
}

// The adjustable quantity settings for this one-time price item.
type CheckoutSessionItemOneTimePriceItemAdjustableQuantity struct {
	// Whether the quantity is adjustable.
	Enabled bool `json:"enabled"`
	// The maximum quantity the customer can purchase.
	Maximum int64 `json:"maximum"`
	// The minimum quantity the customer can purchase.
	Minimum int64 `json:"minimum"`
}

// The items in the one-time price configuration.
type CheckoutSessionItemOneTimePriceItem struct {
	// The adjustable quantity settings for this one-time price item.
	AdjustableQuantity *CheckoutSessionItemOneTimePriceItemAdjustableQuantity `json:"adjustable_quantity"`
	// The price for this one-time price item.
	Price *Price `json:"price"`
	// The quantity for this one-time price item.
	Quantity int64 `json:"quantity"`
	// The [tax rates](https://docs.stripe.com/api/tax_rates) which apply to this line item.
	TaxRates []string `json:"tax_rates"`
}
type CheckoutSessionItemOneTimePrice struct {
	// The description for the one-time price.
	Description string `json:"description"`
	// The items in the one-time price configuration.
	Items []*CheckoutSessionItemOneTimePriceItem `json:"items"`
	// Set of key-value pairs attached to the one-time price.
	Metadata map[string]string `json:"metadata"`
}

// The adjustable quantity settings for this subscription item.
type CheckoutSessionItemSubscriptionItemAdjustableQuantity struct {
	// Whether the quantity is adjustable.
	Enabled bool `json:"enabled"`
	// The maximum quantity the customer can purchase.
	Maximum int64 `json:"maximum"`
	// The minimum quantity the customer can purchase.
	Minimum int64 `json:"minimum"`
}

// The trial offer applied to this subscription item.
type CheckoutSessionItemSubscriptionItemCurrentTrial struct {
	// The ID of the trial offer applied to this subscription item.
	TrialOffer string `json:"trial_offer"`
}

// The items in the subscription.
type CheckoutSessionItemSubscriptionItem struct {
	// The adjustable quantity settings for this subscription item.
	AdjustableQuantity *CheckoutSessionItemSubscriptionItemAdjustableQuantity `json:"adjustable_quantity,omitempty"`
	// The trial offer applied to this subscription item.
	CurrentTrial *CheckoutSessionItemSubscriptionItemCurrentTrial `json:"current_trial"`
	// The price for this subscription item.
	Price *Price `json:"price"`
	// The quantity for this subscription item.
	Quantity int64 `json:"quantity"`
	// The [tax rates](https://docs.stripe.com/api/tax_rates) which apply to this line item.
	TaxRates []string `json:"tax_rates,omitempty"`
}

// Specifies an interval for how often to bill for any pending invoice items.
type CheckoutSessionItemSubscriptionPendingInvoiceItemInterval struct {
	// Specifies invoicing frequency. Either `day`, `week`, `month` or `year`.
	Interval CheckoutSessionItemSubscriptionPendingInvoiceItemIntervalInterval `json:"interval"`
	// The number of intervals between invoices. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks).
	IntervalCount int64 `json:"interval_count"`
}

// Defines how a subscription behaves when a free trial ends.
type CheckoutSessionItemSubscriptionTrialSettingsEndBehavior struct {
	// Indicates how the subscription's billing cycle anchor is reset when a trial ends. If not set, the default is `now`.
	BillingCycleAnchor CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorBillingCycleAnchor `json:"billing_cycle_anchor,omitempty"`
	// Indicates how the subscription should change when the trial ends if the user did not provide a payment method.
	MissingPaymentMethod CheckoutSessionItemSubscriptionTrialSettingsEndBehaviorMissingPaymentMethod `json:"missing_payment_method"`
}

// Settings related to subscription trials.
type CheckoutSessionItemSubscriptionTrialSettings struct {
	// Defines how a subscription behaves when a free trial ends.
	EndBehavior *CheckoutSessionItemSubscriptionTrialSettingsEndBehavior `json:"end_behavior"`
}
type CheckoutSessionItemSubscription struct {
	// The Unix timestamp marking the subscription's backdated start date.
	BackdateStartDate int64 `json:"backdate_start_date"`
	// The description for the subscription.
	Description string `json:"description"`
	// The items in the subscription.
	Items []*CheckoutSessionItemSubscriptionItem `json:"items"`
	// Set of key-value pairs attached to the subscription.
	Metadata map[string]string `json:"metadata"`
	// Specifies an interval for how often to bill for any pending invoice items.
	PendingInvoiceItemInterval *CheckoutSessionItemSubscriptionPendingInvoiceItemInterval `json:"pending_invoice_item_interval"`
	// Determines how to handle prorations when the subscription is updated.
	ProrationBehavior CheckoutSessionItemSubscriptionProrationBehavior `json:"proration_behavior"`
	// The ID of the [Subscription](https://docs.stripe.com/api/subscriptions).
	Subscription *Subscription `json:"subscription"`
	// The Unix timestamp marking when the trial period ends.
	TrialEnd int64 `json:"trial_end"`
	// The number of trial period days before the customer is charged for the first time.
	TrialPeriodDays int64 `json:"trial_period_days"`
	// Settings related to subscription trials.
	TrialSettings *CheckoutSessionItemSubscriptionTrialSettings `json:"trial_settings"`
}

// The items to be purchased by the customer.
type CheckoutSessionItem struct {
	// The key of the item. Guaranteed to be a unique ID within this checkout session's items.
	Key             string                              `json:"key"`
	MetronomeCommit *CheckoutSessionItemMetronomeCommit `json:"metronome_commit,omitempty"`
	OneTimePrice    *CheckoutSessionItemOneTimePrice    `json:"one_time_price,omitempty"`
	Subscription    *CheckoutSessionItemSubscription    `json:"subscription,omitempty"`
	// The type of the item.
	Type CheckoutSessionItemType `json:"type"`
}

// Settings for Managed Payments for this Checkout Session and resulting [PaymentIntents](https://docs.stripe.com/api/payment_intents/object), [Invoices](https://docs.stripe.com/api/invoices/object), and [Subscriptions](https://docs.stripe.com/api/subscriptions/object).
type CheckoutSessionManagedPayments struct {
	// Set to `true` to enable [Managed Payments](https://docs.stripe.com/payments/managed-payments), Stripe's merchant of record solution, for this session.
	Enabled bool `json:"enabled"`
}
type CheckoutSessionMarketingAttributionAdConversion struct {
	// Whether the customer consented to sending conversion data to an advertising platform.
	ConsentCollected bool `json:"consent_collected"`
	// The URL of the web page where the customer converted.
	SourceURL string `json:"source_url"`
	// The user agent of the browser where the customer converted.
	UserAgent string `json:"user_agent"`
}

// Advertising attribution information for this Checkout Session.
type CheckoutSessionMarketingAttribution struct {
	AdConversion *CheckoutSessionMarketingAttributionAdConversion `json:"ad_conversion,omitempty"`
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
type CheckoutSessionNameCollectionBusiness struct {
	// Indicates whether business name collection is enabled for the session
	Enabled bool `json:"enabled"`
	// Whether the customer is required to complete the field before completing the Checkout Session. Defaults to `false`.
	Optional bool `json:"optional"`
}
type CheckoutSessionNameCollectionIndividual struct {
	// Indicates whether individual name collection is enabled for the session
	Enabled bool `json:"enabled"`
	// Whether the customer is required to complete the field before completing the Checkout Session. Defaults to `false`.
	Optional bool `json:"optional"`
}
type CheckoutSessionNameCollection struct {
	Business   *CheckoutSessionNameCollectionBusiness   `json:"business,omitempty"`
	Individual *CheckoutSessionNameCollectionIndividual `json:"individual,omitempty"`
}
type CheckoutSessionOptionalItemAdjustableQuantity struct {
	// Set to true if the quantity can be adjusted to any non-negative integer.
	Enabled bool `json:"enabled"`
	// The maximum quantity of this item the customer can purchase. By default this value is 99. You can specify a value up to 999999.
	Maximum int64 `json:"maximum"`
	// The minimum quantity of this item the customer must purchase, if they choose to purchase it. Because this item is optional, the customer will always be able to remove it from their order, even if the `minimum` configured here is greater than 0. By default this value is 0.
	Minimum int64 `json:"minimum"`
}

// The optional items presented to the customer at checkout.
type CheckoutSessionOptionalItem struct {
	AdjustableQuantity *CheckoutSessionOptionalItemAdjustableQuantity `json:"adjustable_quantity"`
	Price              string                                         `json:"price"`
	Quantity           int64                                          `json:"quantity"`
}
type CheckoutSessionPassThroughFeeCost struct {
	// The pass-through fee before tax.
	AmountSubtotal int64 `json:"amount_subtotal"`
	// The tax on the pass-through fee. Pass-through fees aren't taxed, so this is always 0.
	AmountTax int64 `json:"amount_tax"`
	// The pass-through fee after tax.
	AmountTotal int64 `json:"amount_total"`
	// The amount the provider calculated the fee on.
	CalculationBasisAmount int64 `json:"calculation_basis_amount"`
}

// Information about the payment method configuration used for this Checkout session if using dynamic payment methods.
type CheckoutSessionPaymentMethodConfigurationDetails struct {
	// ID of the payment method configuration used.
	ID string `json:"id"`
	// ID of the parent payment method configuration used.
	Parent string `json:"parent"`
}
type CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptions struct {
	// A URL for custom mandate text
	CustomMandateURL string `json:"custom_mandate_url,omitempty"`
	// List of Stripe products where this mandate can be selected automatically. Returned when the Session is in `setup` mode.
	DefaultFor []CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsDefaultFor `json:"default_for,omitempty"`
	// Description of the interval. Only required if the 'payment_schedule' parameter is 'interval' or 'combined'.
	IntervalDescription string `json:"interval_description"`
	// Payment schedule for the mandate.
	PaymentSchedule CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule `json:"payment_schedule"`
	// Transaction type of the mandate.
	TransactionType CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsTransactionType `json:"transaction_type"`
}
type CheckoutSessionPaymentMethodOptionsACSSDebit struct {
	Currency       string                                                      `json:"currency"`
	MandateOptions *CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptions `json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsACSSDebitSetupFutureUsage `json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate string `json:"target_date,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod CheckoutSessionPaymentMethodOptionsACSSDebitVerificationMethod `json:"verification_method,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsAffirm struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsAffirmCaptureMethod `json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsAffirmSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsAfterpayClearpay struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsAfterpayClearpayCaptureMethod `json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsAfterpayClearpaySetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsAlipay struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsAlipaySetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsAlma struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsAlmaCaptureMethod `json:"capture_method,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsAmazonPay struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsAmazonPayCaptureMethod `json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsAmazonPaySetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsAUBECSDebit struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsAUBECSDebitSetupFutureUsage `json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate string `json:"target_date,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsBACSDebitMandateOptions struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'DDIC' or 'STRIPE'.
	ReferencePrefix string `json:"reference_prefix,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsBACSDebit struct {
	MandateOptions *CheckoutSessionPaymentMethodOptionsBACSDebitMandateOptions `json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsBACSDebitSetupFutureUsage `json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate         string                                                         `json:"target_date,omitempty"`
	VerificationMethod CheckoutSessionPaymentMethodOptionsBACSDebitVerificationMethod `json:"verification_method,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsBancontact struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsBancontactSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsBillie struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsBillieCaptureMethod `json:"capture_method,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsBizumMandateOptions struct{}
type CheckoutSessionPaymentMethodOptionsBizum struct {
	MandateOptions *CheckoutSessionPaymentMethodOptionsBizumMandateOptions `json:"mandate_options,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsBoleto struct {
	// The number of calendar days before a Boleto voucher expires. For example, if you create a Boleto voucher on Monday and you set expires_after_days to 2, the Boleto voucher will expire on Wednesday at 23:59 America/Sao_Paulo time.
	ExpiresAfterDays int64 `json:"expires_after_days"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsBoletoSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsCardInstallments struct {
	// Indicates if installments are enabled
	Enabled bool `json:"enabled,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsCardMandateOptions struct {
	// Maximum or fixed amount for future payments, in the mandate's currency.
	Amount int64 `json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType CheckoutSessionPaymentMethodOptionsCardMandateOptionsAmountType `json:"amount_type,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description string `json:"description,omitempty"`
	// End date of the mandate or subscription. If not provided, the mandate will be active until canceled. If provided, end date should be after start date.
	EndDate int64 `json:"end_date,omitempty"`
	// Specifies payment frequency. One of `day`, `week`, `month`, `year`, or `sporadic`.
	Interval CheckoutSessionPaymentMethodOptionsCardMandateOptionsInterval `json:"interval,omitempty"`
	// The number of intervals between payments. For example, `interval=month` and `interval_count=3` indicates one payment every three months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks). This parameter is optional when `interval=sporadic`.
	IntervalCount int64 `json:"interval_count,omitempty"`
	// Unique identifier for the mandate or subscription.
	Reference string `json:"reference,omitempty"`
	// Start date of the mandate or subscription. Start date should not be lesser than yesterday.
	StartDate int64 `json:"start_date,omitempty"`
	// Specifies the type of mandates supported. Possible values are `india`.
	SupportedTypes []CheckoutSessionPaymentMethodOptionsCardMandateOptionsSupportedType `json:"supported_types,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsCardRestrictions struct {
	// The card brands to block. If a customer enters or selects a card belonging to a blocked brand, they can't complete the payment.
	BrandsBlocked []CheckoutSessionPaymentMethodOptionsCardRestrictionsBrandsBlocked `json:"brands_blocked,omitempty"`
	// Card funding types to block for this Checkout Session. Supported values are `credit`, `debit`, and `prepaid`.
	FundingTypesBlocked []CheckoutSessionPaymentMethodOptionsCardRestrictionsFundingTypesBlocked `json:"funding_types_blocked,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsCard struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod  CheckoutSessionPaymentMethodOptionsCardCaptureMethod   `json:"capture_method,omitempty"`
	Installments   *CheckoutSessionPaymentMethodOptionsCardInstallments   `json:"installments,omitempty"`
	MandateOptions *CheckoutSessionPaymentMethodOptionsCardMandateOptions `json:"mandate_options,omitempty"`
	// Request ability to [capture beyond the standard authorization validity window](https://docs.stripe.com/payments/extended-authorization) for this CheckoutSession.
	RequestDecrementalAuthorization CheckoutSessionPaymentMethodOptionsCardRequestDecrementalAuthorization `json:"request_decremental_authorization,omitempty"`
	// Request ability to [capture beyond the standard authorization validity window](https://docs.stripe.com/payments/extended-authorization) for this CheckoutSession.
	RequestExtendedAuthorization CheckoutSessionPaymentMethodOptionsCardRequestExtendedAuthorization `json:"request_extended_authorization,omitempty"`
	// Request ability to [increment the authorization](https://docs.stripe.com/payments/incremental-authorization) for this CheckoutSession.
	RequestIncrementalAuthorization CheckoutSessionPaymentMethodOptionsCardRequestIncrementalAuthorization `json:"request_incremental_authorization,omitempty"`
	// Request ability to make [multiple captures](https://docs.stripe.com/payments/multicapture) for this CheckoutSession.
	RequestMulticapture CheckoutSessionPaymentMethodOptionsCardRequestMulticapture `json:"request_multicapture,omitempty"`
	// Request ability to [overcapture](https://docs.stripe.com/payments/overcapture) for this CheckoutSession.
	RequestOvercapture CheckoutSessionPaymentMethodOptionsCardRequestOvercapture `json:"request_overcapture,omitempty"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. If not provided, this value defaults to `automatic`. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure CheckoutSessionPaymentMethodOptionsCardRequestThreeDSecure `json:"request_three_d_secure"`
	Restrictions        *CheckoutSessionPaymentMethodOptionsCardRestrictions       `json:"restrictions,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsCardSetupFutureUsage `json:"setup_future_usage,omitempty"`
	// Provides information about a card payment that customers see on their statements. Concatenated with the Kana prefix (shortened Kana descriptor) or Kana statement descriptor that's set on the account to form the complete statement descriptor. Maximum 22 characters. On card statements, the *concatenation* of both prefix and suffix (including separators) will appear truncated to 22 characters.
	StatementDescriptorSuffixKana string `json:"statement_descriptor_suffix_kana,omitempty"`
	// Provides information about a card payment that customers see on their statements. Concatenated with the Kanji prefix (shortened Kanji descriptor) or Kanji statement descriptor that's set on the account to form the complete statement descriptor. Maximum 17 characters. On card statements, the *concatenation* of both prefix and suffix (including separators) will appear truncated to 17 characters.
	StatementDescriptorSuffixKanji string `json:"statement_descriptor_suffix_kanji,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsCashApp struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsCashAppCaptureMethod `json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsCashAppSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransfer struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country string `json:"country"`
}
type CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransfer struct {
	EUBankTransfer *CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransfer `json:"eu_bank_transfer,omitempty"`
	// List of address types that should be returned in the financial_addresses response. If not specified, all valid types will be returned.
	//
	// Permitted values include: `sort_code`, `zengin`, `iban`, or `spei`.
	RequestedAddressTypes []CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType `json:"requested_address_types,omitempty"`
	// The bank transfer type that this PaymentIntent is allowed to use for funding Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
	Type CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferType `json:"type"`
}
type CheckoutSessionPaymentMethodOptionsCustomerBalance struct {
	BankTransfer *CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransfer `json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType CheckoutSessionPaymentMethodOptionsCustomerBalanceFundingType `json:"funding_type"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsCustomerBalanceSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsEPS struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsEPSSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsFPX struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsFPXSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsGiropay struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsGiropaySetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsGrabpay struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsGrabpaySetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsIDEAL struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsIDEALSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsKakaoPay struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsKakaoPayCaptureMethod `json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsKakaoPaySetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsKlarna struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsKlarnaCaptureMethod `json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsKlarnaSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsKonbini struct {
	// The number of calendar days (between 1 and 60) after which Konbini payment instructions will expire. For example, if a PaymentIntent is confirmed with Konbini and `expires_after_days` set to 2 on Monday JST, the instructions will expire on Wednesday 23:59:59 JST.
	ExpiresAfterDays int64 `json:"expires_after_days"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsKonbiniSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsKrCard struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsKrCardCaptureMethod `json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsKrCardSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsLink struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsLinkCaptureMethod `json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsLinkSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsMobilepay struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsMobilepayCaptureMethod `json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsMobilepaySetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsMultibanco struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsMultibancoSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsNaverPay struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsNaverPayCaptureMethod `json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsNaverPaySetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsOXXO struct {
	// The number of calendar days before an OXXO invoice expires. For example, if you create an OXXO invoice on Monday and you set expires_after_days to 2, the OXXO invoice will expire on Wednesday at 23:59 America/Mexico_City time.
	ExpiresAfterDays int64 `json:"expires_after_days"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsOXXOSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsP24 struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsP24SetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsPayco struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsPaycoCaptureMethod `json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsPaycoSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsPayNow struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsPayNowSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsPaypal struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsPaypalCaptureMethod `json:"capture_method,omitempty"`
	// Preferred locale of the PayPal checkout page that the customer is redirected to.
	PreferredLocale string `json:"preferred_locale"`
	// A reference of the PayPal transaction visible to customer which is mapped to PayPal's invoice ID. This must be a globally unique ID if you have configured in your PayPal settings to block multiple payments per invoice ID.
	Reference string `json:"reference"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsPaypalSetupFutureUsage `json:"setup_future_usage,omitempty"`
	// The Stripe connected account IDs of the sellers on the platform for this transaction (optional). Only allowed when [separate charges and transfers](https://stripe.com/docs/connect/separate-charges-and-transfers) are used.
	Subsellers []string `json:"subsellers,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsPaypay struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsPaypaySetupFutureUsage `json:"setup_future_usage,omitempty"`
	// A reference to the merchant subscription this payment corresponds to.
	SubscriptionReference string `json:"subscription_reference,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsPaytoMandateOptions struct {
	// Amount that will be collected. It is required when `amount_type` is `fixed`.
	Amount int64 `json:"amount"`
	// The type of amount that will be collected. The amount charged must be exact or up to the value of `amount` param for `fixed` or `maximum` type respectively. Defaults to `maximum`.
	AmountType CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsAmountType `json:"amount_type"`
	// Date, in YYYY-MM-DD format, after which payments will not be collected. Defaults to no end date.
	EndDate string `json:"end_date"`
	// The periodicity at which payments will be collected. Defaults to `adhoc`.
	PaymentSchedule CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule `json:"payment_schedule"`
	// The number of payments that will be made during a payment period. Defaults to 1 except for when `payment_schedule` is `adhoc`. In that case, it defaults to no limit.
	PaymentsPerPeriod int64 `json:"payments_per_period"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose CheckoutSessionPaymentMethodOptionsPaytoMandateOptionsPurpose `json:"purpose"`
	// Date, in YYYY-MM-DD format, from which payments will be collected. Defaults to confirmation time.
	StartDate string `json:"start_date"`
}
type CheckoutSessionPaymentMethodOptionsPayto struct {
	MandateOptions *CheckoutSessionPaymentMethodOptionsPaytoMandateOptions `json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsPaytoSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsPixMandateOptions struct {
	// Amount to be charged for future payments.
	Amount int64 `json:"amount,omitempty"`
	// Determines if the amount includes the IOF tax.
	AmountIncludesIof CheckoutSessionPaymentMethodOptionsPixMandateOptionsAmountIncludesIof `json:"amount_includes_iof,omitempty"`
	// Type of amount.
	AmountType CheckoutSessionPaymentMethodOptionsPixMandateOptionsAmountType `json:"amount_type,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase.
	Currency Currency `json:"currency,omitempty"`
	// Date when the mandate expires and no further payments will be charged, in `YYYY-MM-DD`.
	EndDate string `json:"end_date,omitempty"`
	// Schedule at which the future payments will be charged.
	PaymentSchedule CheckoutSessionPaymentMethodOptionsPixMandateOptionsPaymentSchedule `json:"payment_schedule,omitempty"`
	// Subscription name displayed to buyers in their bank app.
	Reference string `json:"reference,omitempty"`
	// Start date of the mandate, in `YYYY-MM-DD`.
	StartDate string `json:"start_date,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsPix struct {
	// Determines if the amount includes the IOF tax.
	AmountIncludesIof CheckoutSessionPaymentMethodOptionsPixAmountIncludesIof `json:"amount_includes_iof,omitempty"`
	// The number of seconds after which Pix payment will expire.
	ExpiresAfterSeconds int64                                                 `json:"expires_after_seconds"`
	MandateOptions      *CheckoutSessionPaymentMethodOptionsPixMandateOptions `json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsPixSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsRevolutPay struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsRevolutPayCaptureMethod `json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsRevolutPaySetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsSamsungPay struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsSamsungPayCaptureMethod `json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsSamsungPaySetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsSatispay struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsSatispayCaptureMethod `json:"capture_method,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsScalapay struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsScalapayCaptureMethod `json:"capture_method,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsSEPADebitMandateOptions struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'STRIPE'.
	ReferencePrefix string `json:"reference_prefix,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsSEPADebit struct {
	MandateOptions *CheckoutSessionPaymentMethodOptionsSEPADebitMandateOptions `json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsSEPADebitSetupFutureUsage `json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate string `json:"target_date,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsSequra struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsSequraCaptureMethod `json:"capture_method,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsSofort struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsSofortSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsStripeBalance struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsStripeBalanceSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsSunbit struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod CheckoutSessionPaymentMethodOptionsSunbitCaptureMethod `json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsSunbitSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsSwish struct {
	// The order reference that will be displayed to customers in the Swish application. Defaults to the `id` of the Payment Intent.
	Reference string `json:"reference"`
}
type CheckoutSessionPaymentMethodOptionsTWINT struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsTWINTSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsUpiMandateOptions struct {
	// Amount to be charged for future payments.
	Amount int64 `json:"amount"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType CheckoutSessionPaymentMethodOptionsUpiMandateOptionsAmountType `json:"amount_type"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description string `json:"description"`
	// End date of the mandate or subscription.
	EndDate int64 `json:"end_date"`
}
type CheckoutSessionPaymentMethodOptionsUpi struct {
	MandateOptions *CheckoutSessionPaymentMethodOptionsUpiMandateOptions `json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsUpiSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsFilters struct {
	// The account subcategories to use to filter for possible accounts to link. Valid subcategories are `checking` and `savings`.
	AccountSubcategories []CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory `json:"account_subcategories,omitempty"`
	// The institution to use to filter for possible accounts to link.
	Institution string `json:"institution,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntry struct {
	// Settings for configuring manual entry of account details.
	Mode CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryMode `json:"mode,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnections struct {
	Filters     *CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsFilters     `json:"filters,omitempty"`
	ManualEntry *CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntry `json:"manual_entry,omitempty"`
	// The list of permissions to request. The `payment_method` permission must be included.
	Permissions []CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission `json:"permissions,omitempty"`
	// Data features requested to be retrieved upon account creation.
	Prefetch []CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch `json:"prefetch"`
	// For webview integrations only. Upon completing OAuth login in the native browser, the user will be redirected to this URL to return to your app.
	ReturnURL string `json:"return_url,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsUSBankAccount struct {
	FinancialConnections *CheckoutSessionPaymentMethodOptionsUSBankAccountFinancialConnections `json:"financial_connections,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsUSBankAccountSetupFutureUsage `json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate string `json:"target_date,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod CheckoutSessionPaymentMethodOptionsUSBankAccountVerificationMethod `json:"verification_method,omitempty"`
}
type CheckoutSessionPaymentMethodOptionsWeChatPay struct {
	// The app ID registered with WeChat Pay. Only required when client is iOS or Android.
	AppID string `json:"app_id"`
	// The client type that the end customer will pay from
	Client CheckoutSessionPaymentMethodOptionsWeChatPayClient `json:"client"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage CheckoutSessionPaymentMethodOptionsWeChatPaySetupFutureUsage `json:"setup_future_usage,omitempty"`
}

// Payment-method-specific configuration for the PaymentIntent or SetupIntent of this CheckoutSession.
type CheckoutSessionPaymentMethodOptions struct {
	ACSSDebit        *CheckoutSessionPaymentMethodOptionsACSSDebit        `json:"acss_debit,omitempty"`
	Affirm           *CheckoutSessionPaymentMethodOptionsAffirm           `json:"affirm,omitempty"`
	AfterpayClearpay *CheckoutSessionPaymentMethodOptionsAfterpayClearpay `json:"afterpay_clearpay,omitempty"`
	Alipay           *CheckoutSessionPaymentMethodOptionsAlipay           `json:"alipay,omitempty"`
	Alma             *CheckoutSessionPaymentMethodOptionsAlma             `json:"alma,omitempty"`
	AmazonPay        *CheckoutSessionPaymentMethodOptionsAmazonPay        `json:"amazon_pay,omitempty"`
	AUBECSDebit      *CheckoutSessionPaymentMethodOptionsAUBECSDebit      `json:"au_becs_debit,omitempty"`
	BACSDebit        *CheckoutSessionPaymentMethodOptionsBACSDebit        `json:"bacs_debit,omitempty"`
	Bancontact       *CheckoutSessionPaymentMethodOptionsBancontact       `json:"bancontact,omitempty"`
	Billie           *CheckoutSessionPaymentMethodOptionsBillie           `json:"billie,omitempty"`
	Bizum            *CheckoutSessionPaymentMethodOptionsBizum            `json:"bizum,omitempty"`
	Boleto           *CheckoutSessionPaymentMethodOptionsBoleto           `json:"boleto,omitempty"`
	Card             *CheckoutSessionPaymentMethodOptionsCard             `json:"card,omitempty"`
	CashApp          *CheckoutSessionPaymentMethodOptionsCashApp          `json:"cashapp,omitempty"`
	CustomerBalance  *CheckoutSessionPaymentMethodOptionsCustomerBalance  `json:"customer_balance,omitempty"`
	EPS              *CheckoutSessionPaymentMethodOptionsEPS              `json:"eps,omitempty"`
	FPX              *CheckoutSessionPaymentMethodOptionsFPX              `json:"fpx,omitempty"`
	Giropay          *CheckoutSessionPaymentMethodOptionsGiropay          `json:"giropay,omitempty"`
	Grabpay          *CheckoutSessionPaymentMethodOptionsGrabpay          `json:"grabpay,omitempty"`
	IDEAL            *CheckoutSessionPaymentMethodOptionsIDEAL            `json:"ideal,omitempty"`
	KakaoPay         *CheckoutSessionPaymentMethodOptionsKakaoPay         `json:"kakao_pay,omitempty"`
	Klarna           *CheckoutSessionPaymentMethodOptionsKlarna           `json:"klarna,omitempty"`
	Konbini          *CheckoutSessionPaymentMethodOptionsKonbini          `json:"konbini,omitempty"`
	KrCard           *CheckoutSessionPaymentMethodOptionsKrCard           `json:"kr_card,omitempty"`
	Link             *CheckoutSessionPaymentMethodOptionsLink             `json:"link,omitempty"`
	Mobilepay        *CheckoutSessionPaymentMethodOptionsMobilepay        `json:"mobilepay,omitempty"`
	Multibanco       *CheckoutSessionPaymentMethodOptionsMultibanco       `json:"multibanco,omitempty"`
	NaverPay         *CheckoutSessionPaymentMethodOptionsNaverPay         `json:"naver_pay,omitempty"`
	OXXO             *CheckoutSessionPaymentMethodOptionsOXXO             `json:"oxxo,omitempty"`
	P24              *CheckoutSessionPaymentMethodOptionsP24              `json:"p24,omitempty"`
	Payco            *CheckoutSessionPaymentMethodOptionsPayco            `json:"payco,omitempty"`
	PayNow           *CheckoutSessionPaymentMethodOptionsPayNow           `json:"paynow,omitempty"`
	Paypal           *CheckoutSessionPaymentMethodOptionsPaypal           `json:"paypal,omitempty"`
	Paypay           *CheckoutSessionPaymentMethodOptionsPaypay           `json:"paypay,omitempty"`
	Payto            *CheckoutSessionPaymentMethodOptionsPayto            `json:"payto,omitempty"`
	Pix              *CheckoutSessionPaymentMethodOptionsPix              `json:"pix,omitempty"`
	RevolutPay       *CheckoutSessionPaymentMethodOptionsRevolutPay       `json:"revolut_pay,omitempty"`
	SamsungPay       *CheckoutSessionPaymentMethodOptionsSamsungPay       `json:"samsung_pay,omitempty"`
	Satispay         *CheckoutSessionPaymentMethodOptionsSatispay         `json:"satispay,omitempty"`
	Scalapay         *CheckoutSessionPaymentMethodOptionsScalapay         `json:"scalapay,omitempty"`
	SEPADebit        *CheckoutSessionPaymentMethodOptionsSEPADebit        `json:"sepa_debit,omitempty"`
	Sequra           *CheckoutSessionPaymentMethodOptionsSequra           `json:"sequra,omitempty"`
	Sofort           *CheckoutSessionPaymentMethodOptionsSofort           `json:"sofort,omitempty"`
	StripeBalance    *CheckoutSessionPaymentMethodOptionsStripeBalance    `json:"stripe_balance,omitempty"`
	Sunbit           *CheckoutSessionPaymentMethodOptionsSunbit           `json:"sunbit,omitempty"`
	Swish            *CheckoutSessionPaymentMethodOptionsSwish            `json:"swish,omitempty"`
	TWINT            *CheckoutSessionPaymentMethodOptionsTWINT            `json:"twint,omitempty"`
	Upi              *CheckoutSessionPaymentMethodOptionsUpi              `json:"upi,omitempty"`
	USBankAccount    *CheckoutSessionPaymentMethodOptionsUSBankAccount    `json:"us_bank_account,omitempty"`
	WeChatPay        *CheckoutSessionPaymentMethodOptionsWeChatPay        `json:"wechat_pay,omitempty"`
}

// Configures an application fee transferred to the application owner's Stripe account.
type CheckoutSessionPaymentSettingsApplicationFeeData struct {
	// The application fee amount, in the currency's smallest unit, applied to the initial payment.
	InitialAmount int64 `json:"initial_amount"`
	// The percentage of each payment collected as an application fee.
	PercentageDecimal decimal.Decimal `json:"percentage_decimal"`
}

// Configures the amount transferred to the destination account.
type CheckoutSessionPaymentSettingsTransferDataTransferAmount struct {
	// The amount, in the currency's smallest unit, transferred from the initial payment.
	InitialAmount int64 `json:"initial_amount"`
	// The percentage of each payment transferred to the destination account.
	PercentageDecimal decimal.Decimal `json:"percentage_decimal"`
}

// Configures automatic transfers to a connected account when payments succeed.
type CheckoutSessionPaymentSettingsTransferData struct {
	// The connected account that receives funds from payments created by this Checkout Session.
	Destination string `json:"destination"`
	// Configures the amount transferred to the destination account.
	TransferAmount *CheckoutSessionPaymentSettingsTransferDataTransferAmount `json:"transfer_amount"`
}
type CheckoutSessionPaymentSettings struct {
	// Configures an application fee transferred to the application owner's Stripe account.
	ApplicationFeeData *CheckoutSessionPaymentSettingsApplicationFeeData `json:"application_fee_data,omitempty"`
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod string `json:"capture_method"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description string `json:"description"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// Indicates that you intend to make future payments with the payment method collected by this Checkout Session.
	SetupFutureUsage CheckoutSessionPaymentSettingsSetupFutureUsage `json:"setup_future_usage"`
	// Text that appears on the customer's statement as the statement descriptor for a non-card charge. This value overrides the account's default statement descriptor.
	StatementDescriptor string `json:"statement_descriptor"`
	// Configures automatic transfers to a connected account when payments succeed.
	TransferData *CheckoutSessionPaymentSettingsTransferData `json:"transfer_data,omitempty"`
	// A string that identifies the initial payment as part of a group.
	TransferGroup string `json:"transfer_group,omitempty"`
}

// Permissions for updating the Checkout Session.
type CheckoutSessionPermissionsUpdate struct {
	// Determines which entity is allowed to update the line items.
	//
	// Default is `client_only`. Stripe Checkout client will automatically update the line items. If set to `server_only`, only your server is allowed to update the line items.
	//
	// When set to `server_only`, you must add the onLineItemsChange event handler when initializing the Stripe Checkout client and manually update the line items from your server using the Stripe API.
	LineItems CheckoutSessionPermissionsUpdateLineItems `json:"line_items,omitempty"`
	// Determines which entity is allowed to update the shipping details.
	//
	// Default is `client_only`. Stripe Checkout client will automatically update the shipping details. If set to `server_only`, only your server is allowed to update the shipping details.
	//
	// This parameter is only supported when `ui_mode=elements`.
	ShippingDetails CheckoutSessionPermissionsUpdateShippingDetails `json:"shipping_details"`
}

// This property is used to set up permissions for various actions (e.g., update) on the CheckoutSession object.
//
// For specific permissions, please refer to their dedicated subsections, such as `permissions.update_shipping_details`.
type CheckoutSessionPermissions struct {
	// Permissions for updating the Checkout Session.
	Update *CheckoutSessionPermissionsUpdate `json:"update,omitempty"`
	// Determines which entity is allowed to update the line items.
	//
	// Default is `client_only`. Stripe Checkout client will automatically update the line items. If set to `server_only`, only your server is allowed to update the line items.
	//
	// When set to `server_only`, you must add the onLineItemsChange event handler when initializing the Stripe Checkout client and manually update the line items from your server using the Stripe API.
	UpdateLineItems CheckoutSessionPermissionsUpdateLineItems `json:"update_line_items,omitempty"`
	// Determines which entity is allowed to update the shipping details.
	//
	// Default is `client_only`. Stripe Checkout client will automatically update the shipping details. If set to `server_only`, only your server is allowed to update the shipping details.
	//
	// This parameter is only supported when `ui_mode=elements`.
	UpdateShippingDetails CheckoutSessionPermissionsUpdateShippingDetails `json:"update_shipping_details"`
}
type CheckoutSessionPhoneNumberCollection struct {
	// Indicates whether phone number collection is enabled for the session
	Enabled bool `json:"enabled"`
}
type CheckoutSessionPresentmentDetails struct {
	// Amount intended to be collected by this payment, denominated in `presentment_currency`.
	PresentmentAmount int64 `json:"presentment_amount"`
	// Currency presented to the customer during payment.
	PresentmentCurrency Currency `json:"presentment_currency"`
}

// The redaction status of the Checkout Session. If the Session is not redacted, this field is null.
type CheckoutSessionRedaction struct {
	// Indicates whether this object and its related objects have been redacted or not.
	Status CheckoutSessionRedactionStatus `json:"status"`
}

// Controls saved payment method settings for the session. Only available in `payment` and `subscription` mode.
type CheckoutSessionSavedPaymentMethodOptions struct {
	// Uses the `allow_redisplay` value of each saved payment method to filter the set presented to a returning customer. By default, only saved payment methods with 'allow_redisplay: ‘always' are shown in Checkout.
	AllowRedisplayFilters []CheckoutSessionSavedPaymentMethodOptionsAllowRedisplayFilter `json:"allow_redisplay_filters"`
	// The ID of a saved payment method to select when the Payment Element renders, for example `pm_1MqLiJLkdIwHu7ixUEgbFdYF`. Takes precedence over the customer's default payment method. If the ID doesn't match one of the payment methods the Element is displaying, the Element selects a payment method as it normally would and no error is returned. Preselecting a payment method never changes which payment methods the Element displays, and never modifies the payment method, the customer, or this session. The preselection is fixed once set. To preselect a different payment method, create a new session. An Element that's already on the page keeps its current selection.
	PaymentMethodPreselect string `json:"payment_method_preselect,omitempty"`
	// Enable customers to choose if they wish to remove their saved payment methods. Disabled by default.
	PaymentMethodRemove CheckoutSessionSavedPaymentMethodOptionsPaymentMethodRemove `json:"payment_method_remove"`
	// Enable customers to choose if they wish to save their payment method for future use. Disabled by default.
	PaymentMethodSave CheckoutSessionSavedPaymentMethodOptionsPaymentMethodSave `json:"payment_method_save"`
}

// When set, provides configuration for Checkout to collect a shipping address from a customer.
type CheckoutSessionShippingAddressCollection struct {
	// An array of two-letter ISO country codes representing which countries Checkout should provide as options for
	// shipping locations. Unsupported country codes: `AS, CX, CC, CU, HM, IR, KP, MH, FM, NF, MP, PW, SY, UM, VI`.
	AllowedCountries []string `json:"allowed_countries"`
}

// The taxes applied to the shipping rate.
type CheckoutSessionShippingCostTax struct {
	// Amount of tax applied for this rate.
	Amount int64 `json:"amount"`
	// Tax rates can be applied to [invoices](https://docs.stripe.com/invoicing/taxes/tax-rates), [subscriptions](https://docs.stripe.com/billing/taxes/tax-rates) and [Checkout Sessions](https://docs.stripe.com/payments/checkout/use-manual-tax-rates) to collect tax.
	//
	// Related guide: [Tax rates](https://docs.stripe.com/billing/taxes/tax-rates)
	Rate *TaxRate `json:"rate"`
	// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
	TaxabilityReason CheckoutSessionShippingCostTaxTaxabilityReason `json:"taxability_reason"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount int64 `json:"taxable_amount"`
}

// The details of the customer cost of shipping, including the customer chosen ShippingRate.
type CheckoutSessionShippingCost struct {
	// Total shipping cost before any discounts or taxes are applied.
	AmountSubtotal int64 `json:"amount_subtotal"`
	// Total tax amount applied due to shipping costs. If no tax was applied, defaults to 0.
	AmountTax int64 `json:"amount_tax"`
	// Total shipping cost after discounts and taxes are applied.
	AmountTotal int64 `json:"amount_total"`
	// The ID of the ShippingRate for this order.
	ShippingRate *ShippingRate `json:"shipping_rate"`
	// The taxes applied to the shipping rate.
	Taxes []*CheckoutSessionShippingCostTax `json:"taxes,omitempty"`
}

// The shipping rate options applied to this Session.
type CheckoutSessionShippingOption struct {
	// A non-negative integer in cents representing how much to charge.
	ShippingAmount int64 `json:"shipping_amount"`
	// The shipping rate.
	ShippingRate *ShippingRate `json:"shipping_rate"`
	// The tax rates applied to this shipping option.
	TaxRates []string `json:"tax_rates,omitempty"`
}
type CheckoutSessionSurchargeCost struct {
	// Total surcharge cost before taxes are applied.
	AmountSubtotal int64 `json:"amount_subtotal"`
	// Total tax amount applied due to surcharging. If no tax was applied, defaults to 0.
	AmountTax int64 `json:"amount_tax"`
	// Total surcharge cost after taxes are applied.
	AmountTotal int64 `json:"amount_total"`
}
type CheckoutSessionTaxIDCollection struct {
	// Indicates whether tax ID collection is enabled for the session
	Enabled bool `json:"enabled"`
	// Indicates whether a tax ID is required on the payment page
	Required CheckoutSessionTaxIDCollectionRequired `json:"required"`
}

// The aggregated discounts.
type CheckoutSessionTotalDetailsBreakdownDiscount struct {
	// The amount discounted.
	Amount int64 `json:"amount"`
	// A discount represents the actual application of a [coupon](https://docs.stripe.com/api#coupons) or [promotion code](https://docs.stripe.com/api#promotion_codes).
	// It contains information about when the discount began, when it will end, and what it is applied to.
	//
	// Related guide: [Applying discounts to subscriptions](https://docs.stripe.com/billing/subscriptions/discounts)
	Discount *Discount `json:"discount"`
}

// The aggregated tax amounts by rate.
type CheckoutSessionTotalDetailsBreakdownTax struct {
	// Amount of tax applied for this rate.
	Amount int64 `json:"amount"`
	// Tax rates can be applied to [invoices](https://docs.stripe.com/invoicing/taxes/tax-rates), [subscriptions](https://docs.stripe.com/billing/taxes/tax-rates) and [Checkout Sessions](https://docs.stripe.com/payments/checkout/use-manual-tax-rates) to collect tax.
	//
	// Related guide: [Tax rates](https://docs.stripe.com/billing/taxes/tax-rates)
	Rate *TaxRate `json:"rate"`
	// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
	TaxabilityReason CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReason `json:"taxability_reason"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount int64 `json:"taxable_amount"`
}
type CheckoutSessionTotalDetailsBreakdown struct {
	// The aggregated discounts.
	Discounts []*CheckoutSessionTotalDetailsBreakdownDiscount `json:"discounts"`
	// The aggregated tax amounts by rate.
	Taxes []*CheckoutSessionTotalDetailsBreakdownTax `json:"taxes"`
}

// Tax and discount details for the computed total amount.
type CheckoutSessionTotalDetails struct {
	// This is the sum of all the discounts.
	AmountDiscount int64 `json:"amount_discount"`
	// The pass-through fee added to the Checkout Session, before tax.
	AmountPassThroughFee int64 `json:"amount_pass_through_fee,omitempty"`
	// This is the sum of all the shipping amounts.
	AmountShipping int64 `json:"amount_shipping"`
	// The surcharge amount that was applied to the Checkout Session.
	AmountSurcharge int64 `json:"amount_surcharge,omitempty"`
	// This is the sum of all the tax amounts.
	AmountTax int64                                 `json:"amount_tax"`
	Breakdown *CheckoutSessionTotalDetailsBreakdown `json:"breakdown,omitempty"`
}
type CheckoutSessionWalletOptionsLink struct {
	// Describes whether Checkout should display Link. Defaults to `auto`.
	Display CheckoutSessionWalletOptionsLinkDisplay `json:"display,omitempty"`
}

// Wallet-specific configuration for this Checkout Session.
type CheckoutSessionWalletOptions struct {
	Link *CheckoutSessionWalletOptionsLink `json:"link,omitempty"`
}
type CheckoutSessionCheckoutItemRateCardSubscriptionItem struct {
	BillingCadence       string            `json:"billing_cadence,omitempty"`
	Metadata             map[string]string `json:"metadata"`
	RateCard             string            `json:"rate_card"`
	RateCardSubscription string            `json:"rate_card_subscription,omitempty"`
	RateCardVersion      string            `json:"rate_card_version"`
}
type CheckoutSessionCheckoutItemPricingPlanSubscriptionItemComponentConfigurationsLicenseFeeComponent struct {
	Quantity int64 `json:"quantity"`
}
type CheckoutSessionCheckoutItemPricingPlanSubscriptionItemComponentConfigurations struct {
	LicenseFeeComponent *CheckoutSessionCheckoutItemPricingPlanSubscriptionItemComponentConfigurationsLicenseFeeComponent `json:"license_fee_component,omitempty"`
	Type                CheckoutSessionCheckoutItemPricingPlanSubscriptionItemComponentConfigurationsType                 `json:"type"`
}
type CheckoutSessionCheckoutItemPricingPlanSubscriptionItem struct {
	BillingCadence          string                                                                                    `json:"billing_cadence,omitempty"`
	ComponentConfigurations map[string]*CheckoutSessionCheckoutItemPricingPlanSubscriptionItemComponentConfigurations `json:"component_configurations"`
	Metadata                map[string]string                                                                         `json:"metadata"`
	PricingPlan             string                                                                                    `json:"pricing_plan"`
	PricingPlanSubscription string                                                                                    `json:"pricing_plan_subscription,omitempty"`
	PricingPlanVersion      string                                                                                    `json:"pricing_plan_version"`
}
type CheckoutSessionCheckoutItem struct {
	PricingPlanSubscriptionItem *CheckoutSessionCheckoutItemPricingPlanSubscriptionItem `json:"pricing_plan_subscription_item,omitempty"`
	RateCardSubscriptionItem    *CheckoutSessionCheckoutItemRateCardSubscriptionItem    `json:"rate_card_subscription_item,omitempty"`
	Type                        CheckoutSessionCheckoutItemType                         `json:"type"`
}

// A Checkout Session represents your customer's session as they pay for
// one-time purchases or subscriptions through [Checkout](https://docs.stripe.com/payments/checkout)
// or [Payment Links](https://docs.stripe.com/payments/payment-links). We recommend creating a
// new Session each time your customer attempts to pay.
//
// Once payment is successful, the Checkout Session will contain a reference
// to the [Customer](https://docs.stripe.com/api/customers), and either the successful
// [PaymentIntent](https://docs.stripe.com/api/payment_intents) or an active
// [Subscription](https://docs.stripe.com/api/subscriptions).
//
// You can create a Checkout Session on your server and redirect to its URL
// to begin Checkout.
//
// Related guide: [Checkout quickstart](https://docs.stripe.com/checkout/quickstart)
type CheckoutSession struct {
	APIResource
	// Settings for price localization with [Adaptive Pricing](https://docs.stripe.com/payments/checkout/adaptive-pricing).
	AdaptivePricing *CheckoutSessionAdaptivePricing `json:"adaptive_pricing"`
	// When set, provides configuration for actions to take if this Checkout Session expires.
	AfterExpiration *CheckoutSessionAfterExpiration `json:"after_expiration"`
	// A list of the types of payment methods (e.g., `card`) this Checkout Session can accept.
	AllowedPaymentMethodTypes []string `json:"allowed_payment_method_types"`
	// Enables user redeemable promotion codes.
	AllowPromotionCodes bool `json:"allow_promotion_codes"`
	// Total of all items before discounts or taxes are applied.
	AmountSubtotal int64 `json:"amount_subtotal"`
	// Total of all items after discounts and taxes are applied.
	AmountTotal int64 `json:"amount_total"`
	// Determines whether the customer's attempt to pay must be manually approved.
	//
	// Default is `auto`, when the customer's attempt to pay is approved automatically with no action required on your server.
	//
	// When set to `manual`, you must approve the customer's attempt to pay by calling [approve](https://docs.stripe.com/api/checkout/sessions/approve) from your server.
	ApprovalMethod          CheckoutSessionApprovalMethod           `json:"approval_method,omitempty"`
	AutomaticPassThroughFee *CheckoutSessionAutomaticPassThroughFee `json:"automatic_pass_through_fee,omitempty"`
	AutomaticSurcharge      *CheckoutSessionAutomaticSurcharge      `json:"automatic_surcharge,omitempty"`
	AutomaticTax            *CheckoutSessionAutomaticTax            `json:"automatic_tax"`
	// Describes whether Checkout should collect the customer's billing address. Defaults to `auto`.
	BillingAddressCollection CheckoutSessionBillingAddressCollection `json:"billing_address_collection"`
	BrandingSettings         *CheckoutSessionBrandingSettings        `json:"branding_settings,omitempty"`
	// If set, Checkout displays a back button and customers will be directed to this URL if they decide to cancel payment and return to your website.
	CancelURL     string                         `json:"cancel_url"`
	CheckoutItems []*CheckoutSessionCheckoutItem `json:"checkout_items,omitempty"`
	// A unique string to reference the Checkout Session. This can be a
	// customer ID, a cart ID, or similar, and can be used to reconcile the
	// Session with your internal systems.
	ClientReferenceID string `json:"client_reference_id"`
	// The client secret of your Checkout Session. Applies to Checkout Sessions with `ui_mode: embedded_page` or `ui_mode: elements`. For `ui_mode: embedded_page`, the client secret is to be used when initializing Stripe.js embedded checkout.
	//  For `ui_mode: elements`, use the client secret with [initCheckout](https://docs.stripe.com/js/custom_checkout/init) on your front end.
	ClientSecret string `json:"client_secret"`
	// Information about the customer collected within the Checkout Session.
	CollectedInformation *CheckoutSessionCollectedInformation `json:"collected_information"`
	// Results of `consent_collection` for this session.
	Consent *CheckoutSessionConsent `json:"consent"`
	// When set, provides configuration for the Checkout Session to gather active consent from customers.
	ConsentCollection *CheckoutSessionConsentCollection `json:"consent_collection"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// Currency conversion details for [Adaptive Pricing](https://docs.stripe.com/payments/checkout/adaptive-pricing) sessions created before 2025-03-31.
	CurrencyConversion *CheckoutSessionCurrencyConversion `json:"currency_conversion"`
	// The customer's pending attempt to pay that requires your approval. Contains information about the customer and their payment details.
	CurrentAttempt *CheckoutSessionCurrentAttempt `json:"current_attempt,omitempty"`
	// The ID of the customer for this Session.
	// For Checkout Sessions in `subscription` mode or Checkout Sessions with `customer_creation` set as `always` in `payment` mode, Checkout
	// will create a new customer object based on information provided
	// during the payment flow unless an existing customer was provided when
	// the Session was created.
	Customer *Customer `json:"customer"`
	// The ID of the account for this Session.
	CustomerAccount string `json:"customer_account"`
	// Configure whether a Checkout Session creates a Customer when the Checkout Session completes.
	CustomerCreation CheckoutSessionCustomerCreation `json:"customer_creation"`
	// The customer details including the customer's tax exempt status and the customer's tax IDs. Customer's address details are not present on Sessions in `setup` mode.
	CustomerDetails *CheckoutSessionCustomerDetails `json:"customer_details"`
	// If provided, this value will be used when the Customer object is created.
	// If not provided, customers will be asked to enter their email address.
	// Use this parameter to prefill customer data if you already have an email
	// on file. To access information about the customer once the payment flow is
	// complete, use the `customer` attribute.
	CustomerEmail string `json:"customer_email"`
	// Collect additional information from your customer using custom fields. Up to 3 fields are supported. You can't set this parameter if `ui_mode` is `elements`.
	CustomFields []*CheckoutSessionCustomField `json:"custom_fields"`
	// A list of the types of [custom payment methods](https://docs.stripe.com/payments/payment-methods/custom-payment-methods) (e.g. cpmt_123) this Checkout
	// Session is allowed to accept.
	CustomPaymentMethodTypes []string                   `json:"custom_payment_method_types,omitempty"`
	CustomText               *CheckoutSessionCustomText `json:"custom_text"`
	// List of coupons and promotion codes attached to the Checkout Session.
	Discounts []*CheckoutSessionDiscount `json:"discounts"`
	// A list of the types of payment methods (e.g., `card`) that should be excluded from this Checkout Session. This should only be used when payment methods for this Checkout Session are managed through the [Stripe Dashboard](https://dashboard.stripe.com/settings/payment_methods).
	ExcludedPaymentMethodTypes []string `json:"excluded_payment_method_types,omitempty"`
	// The timestamp at which the Checkout Session will expire.
	ExpiresAt int64 `json:"expires_at"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// The integration identifier for this Checkout Session. Multiple Checkout Sessions can have the same integration identifier.
	IntegrationIdentifier string `json:"integration_identifier"`
	// ID of the invoice created by the Checkout Session, if it exists.
	Invoice *Invoice `json:"invoice"`
	// Details on the state of invoice creation for the Checkout Session.
	InvoiceCreation *CheckoutSessionInvoiceCreation `json:"invoice_creation"`
	// The items to be purchased by the customer.
	Items []*CheckoutSessionItem `json:"items,omitempty"`
	// The line items purchased by the customer. When expanded, this list includes only the first 10 items. Check `has_more` and use the [list line items endpoint](https://docs.stripe.com/api/checkout/sessions/line_items) to retrieve the remaining items.
	LineItems *LineItemList `json:"line_items,omitempty"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// The IETF language tag of the locale Checkout is displayed in. If blank or `auto`, the browser's locale is used.
	Locale string `json:"locale"`
	// Settings for Managed Payments for this Checkout Session and resulting [PaymentIntents](https://docs.stripe.com/api/payment_intents/object), [Invoices](https://docs.stripe.com/api/invoices/object), and [Subscriptions](https://docs.stripe.com/api/subscriptions/object).
	ManagedPayments *CheckoutSessionManagedPayments `json:"managed_payments"`
	// Advertising attribution information for this Checkout Session.
	MarketingAttributions []*CheckoutSessionMarketingAttribution `json:"marketing_attributions,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// The mode of the Checkout Session.
	Mode           CheckoutSessionMode            `json:"mode"`
	NameCollection *CheckoutSessionNameCollection `json:"name_collection,omitempty"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The account on behalf of which to charge. See the [Connect documentation](https://support.stripe.com/questions/sending-invoices-on-behalf-of-connected-accounts) for details.
	OnBehalfOf string `json:"on_behalf_of,omitempty"`
	// The optional items presented to the customer at checkout.
	OptionalItems []*CheckoutSessionOptionalItem `json:"optional_items,omitempty"`
	// Where the user is coming from. This informs the optimizations that are applied to the session.
	OriginContext      CheckoutSessionOriginContext       `json:"origin_context"`
	PassThroughFeeCost *CheckoutSessionPassThroughFeeCost `json:"pass_through_fee_cost,omitempty"`
	// The ID of the PaymentIntent for Checkout Sessions in `payment` mode. You can't confirm or cancel the PaymentIntent for a Checkout Session. To cancel, [expire the Checkout Session](https://docs.stripe.com/api/checkout/sessions/expire) instead.
	PaymentIntent *PaymentIntent `json:"payment_intent"`
	// The ID of the Payment Link that created this Session.
	PaymentLink *PaymentLink `json:"payment_link"`
	// Configure whether a Checkout Session should collect a payment method. Can only be set in `subscription` mode. Defaults to `always`.
	PaymentMethodCollection CheckoutSessionPaymentMethodCollection `json:"payment_method_collection"`
	// Information about the payment method configuration used for this Checkout session if using dynamic payment methods.
	PaymentMethodConfigurationDetails *CheckoutSessionPaymentMethodConfigurationDetails `json:"payment_method_configuration_details"`
	// Payment-method-specific configuration for the PaymentIntent or SetupIntent of this CheckoutSession.
	PaymentMethodOptions *CheckoutSessionPaymentMethodOptions `json:"payment_method_options"`
	// A list of the types of payment methods (e.g. card) this Checkout
	// Session is allowed to accept.
	PaymentMethodTypes []string `json:"payment_method_types"`
	// The [Payment Record](https://docs.stripe.com/api/payment-record) for this Checkout Session.
	PaymentRecord *PaymentRecord `json:"payment_record,omitempty"`
	// The ID of the Payment Reservation for this Checkout Session.
	PaymentReservation string                          `json:"payment_reservation,omitempty"`
	PaymentSettings    *CheckoutSessionPaymentSettings `json:"payment_settings,omitempty"`
	// The payment status of the Checkout Session, one of `paid`, `unpaid`, or `no_payment_required`.
	// You can use this value to decide when to fulfill your customer's order.
	PaymentStatus CheckoutSessionPaymentStatus `json:"payment_status"`
	// This property is used to set up permissions for various actions (e.g., update) on the CheckoutSession object.
	//
	// For specific permissions, please refer to their dedicated subsections, such as `permissions.update_shipping_details`.
	Permissions           *CheckoutSessionPermissions           `json:"permissions"`
	PhoneNumberCollection *CheckoutSessionPhoneNumberCollection `json:"phone_number_collection,omitempty"`
	PresentmentDetails    *CheckoutSessionPresentmentDetails    `json:"presentment_details,omitempty"`
	// The ID of the pricing experiment assignment used to create this Checkout Session.
	PricingExperimentAssignment string `json:"pricing_experiment_assignment,omitempty"`
	// The ID of the original expired Checkout Session that triggered the recovery flow.
	RecoveredFrom string `json:"recovered_from"`
	// The redaction status of the Checkout Session. If the Session is not redacted, this field is null.
	Redaction *CheckoutSessionRedaction `json:"redaction,omitempty"`
	// This parameter applies to `ui_mode: embedded_page`. Learn more about the [redirect behavior](https://docs.stripe.com/payments/checkout/custom-success-page?payment-ui=embedded-form) of embedded sessions. Defaults to `always`.
	RedirectOnCompletion CheckoutSessionRedirectOnCompletion `json:"redirect_on_completion,omitempty"`
	// Applies to Checkout Sessions with `ui_mode: embedded_page` or `ui_mode: elements`. The URL to redirect your customer back to after they authenticate or cancel their payment on the payment method's app or site.
	ReturnURL string `json:"return_url,omitempty"`
	// Controls saved payment method settings for the session. Only available in `payment` and `subscription` mode.
	SavedPaymentMethodOptions *CheckoutSessionSavedPaymentMethodOptions `json:"saved_payment_method_options"`
	// The ID of the SetupIntent for Checkout Sessions in `setup` mode. You can't confirm or cancel the SetupIntent for a Checkout Session. To cancel, [expire the Checkout Session](https://docs.stripe.com/api/checkout/sessions/expire) instead.
	SetupIntent *SetupIntent `json:"setup_intent"`
	// When set, provides configuration for Checkout to collect a shipping address from a customer.
	ShippingAddressCollection *CheckoutSessionShippingAddressCollection `json:"shipping_address_collection"`
	// The details of the customer cost of shipping, including the customer chosen ShippingRate.
	ShippingCost *CheckoutSessionShippingCost `json:"shipping_cost"`
	// The shipping rate options applied to this Session.
	ShippingOptions []*CheckoutSessionShippingOption `json:"shipping_options"`
	// The status of the Checkout Session, one of `open`, `complete`, or `expired`.
	Status CheckoutSessionStatus `json:"status"`
	// Describes the type of transaction being performed by Checkout in order to customize
	// relevant text on the page, such as the submit button. `submit_type` can only be
	// specified on Checkout Sessions in `payment` or `subscription` mode. If blank or `auto`,
	// `pay` is used for `payment` mode sessions and `subscribe` for `subscription` mode sessions.
	SubmitType CheckoutSessionSubmitType `json:"submit_type"`
	// The ID of the [Subscription](https://docs.stripe.com/api/subscriptions) for Checkout Sessions in `subscription` mode.
	Subscription *Subscription `json:"subscription"`
	// The URL the customer will be directed to after the payment or
	// subscription creation is successful.
	SuccessURL      string                          `json:"success_url"`
	SurchargeCost   *CheckoutSessionSurchargeCost   `json:"surcharge_cost,omitempty"`
	TaxIDCollection *CheckoutSessionTaxIDCollection `json:"tax_id_collection,omitempty"`
	// Tax and discount details for the computed total amount.
	TotalDetails *CheckoutSessionTotalDetails `json:"total_details"`
	// The UI mode of the Session. Defaults to `hosted_page`.
	UIMode CheckoutSessionUIMode `json:"ui_mode"`
	// The URL to the Checkout Session. Applies to Checkout Sessions with `ui_mode: hosted_page`. Redirect customers to this URL to take them to Checkout. If you're using [Custom Domains](https://docs.stripe.com/payments/checkout/custom-domains), the URL will use your subdomain. Otherwise, it'll use `checkout.stripe.com.`
	// This value is only present when the session is active.
	URL string `json:"url"`
	// Wallet-specific configuration for this Checkout Session.
	WalletOptions *CheckoutSessionWalletOptions `json:"wallet_options"`
}

// CheckoutSessionList is a list of Sessions as retrieved from a list endpoint.
type CheckoutSessionList struct {
	APIResource
	ListMeta
	Data []*CheckoutSession `json:"data"`
}

// UnmarshalJSON handles deserialization of a CheckoutSession.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (c *CheckoutSession) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		c.ID = id
		return nil
	}

	type checkoutSession CheckoutSession
	var v checkoutSession
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*c = CheckoutSession(v)
	return nil
}
