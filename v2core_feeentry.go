//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "time"

// The category of network cost. Currently populated only for IC+ network costs.
type V2CoreFeeEntryChargedByNetworkCostType string

// List of values that V2CoreFeeEntryChargedByNetworkCostType can take
const (
	V2CoreFeeEntryChargedByNetworkCostTypeCardScheme                 V2CoreFeeEntryChargedByNetworkCostType = "card_scheme"
	V2CoreFeeEntryChargedByNetworkCostTypeDiscount                   V2CoreFeeEntryChargedByNetworkCostType = "discount"
	V2CoreFeeEntryChargedByNetworkCostTypeInterchange                V2CoreFeeEntryChargedByNetworkCostType = "interchange"
	V2CoreFeeEntryChargedByNetworkCostTypeNonTransactionalCardScheme V2CoreFeeEntryChargedByNetworkCostType = "non_transactional_card_scheme"
)

// The type of entity that charged this fee.
type V2CoreFeeEntryChargedByType string

// List of values that V2CoreFeeEntryChargedByType can take
const (
	V2CoreFeeEntryChargedByTypeApplication              V2CoreFeeEntryChargedByType = "application"
	V2CoreFeeEntryChargedByTypeNetwork                  V2CoreFeeEntryChargedByType = "network"
	V2CoreFeeEntryChargedByTypeSharedPaymentTokenIssuer V2CoreFeeEntryChargedByType = "shared_payment_token_issuer"
	V2CoreFeeEntryChargedByTypeStripe                   V2CoreFeeEntryChargedByType = "stripe"
)

// The reason this fee entry was created.
type V2CoreFeeEntryReason string

// List of values that V2CoreFeeEntryReason can take
const (
	V2CoreFeeEntryReasonOther         V2CoreFeeEntryReason = "other"
	V2CoreFeeEntryReasonProcessingFee V2CoreFeeEntryReason = "processing_fee"
	V2CoreFeeEntryReasonRefund        V2CoreFeeEntryReason = "refund"
	V2CoreFeeEntryReasonRefundFailure V2CoreFeeEntryReason = "refund_failure"
	V2CoreFeeEntryReasonReprice       V2CoreFeeEntryReason = "reprice"
	V2CoreFeeEntryReasonTierTrueUp    V2CoreFeeEntryReason = "tier_true_up"
)

// The current billing status of the fee. Every FeeEntry eventually transitions
// from `assessed` to `billed` when its associated FeeBatch is billed. While
// `assessed`, its FeeBatch association can change if the assigned batch is canceled.
// Once `billed`, the status and FeeBatch association are terminal.
type V2CoreFeeEntryStatus string

// List of values that V2CoreFeeEntryStatus can take
const (
	V2CoreFeeEntryStatusAssessed V2CoreFeeEntryStatus = "assessed"
	V2CoreFeeEntryStatusBilled   V2CoreFeeEntryStatus = "billed"
)

// The category of this fee.
type V2CoreFeeEntryType string

// List of values that V2CoreFeeEntryType can take
const (
	V2CoreFeeEntryTypeApplicationFee V2CoreFeeEntryType = "application_fee"
	V2CoreFeeEntryTypePassthroughFee V2CoreFeeEntryType = "passthrough_fee"
	V2CoreFeeEntryTypeReferralFee    V2CoreFeeEntryType = "referral_fee"
	V2CoreFeeEntryTypeStripeFee      V2CoreFeeEntryType = "stripe_fee"
)

// The fee amount.
type V2CoreFeeEntryAmount struct {
	// A lowercase alpha3 currency code like "usd".
	Currency Currency `json:"currency"`
	// In major units like "1.23" for 1.23 USD.
	Value string `json:"value"`
}

// Details for a fee charged by a Connect application.
type V2CoreFeeEntryChargedByApplication struct {
	// Human-readable product name, e.g. "Card payments - Stripe fee".
	FeatureName string `json:"feature_name,omitempty"`
}

// Details for a fee charged by the payment network.
type V2CoreFeeEntryChargedByNetwork struct {
	// The card brand for this network cost, e.g. `visa`, `mastercard`, `amex`,
	// `cartes_bancaires` or `unknown`. The list of values is non-exhaustive. Null for network
	// fees that aren't tied to a card brand.
	CardBrand string `json:"card_brand,omitempty"`
	// The human-readable network plan name, matching the Cost+ IC+ report. This is a display
	// string, not a stable identifier.
	CostPlanName string `json:"cost_plan_name,omitempty"`
	// The category of network cost. Currently populated only for IC+ network costs.
	CostType V2CoreFeeEntryChargedByNetworkCostType `json:"cost_type,omitempty"`
	// Human-readable product name, e.g. "Card payments - Network fee".
	FeatureName string `json:"feature_name,omitempty"`
}

// Details for a referral fee charged by a Shared Payment Token issuer.
type V2CoreFeeEntryChargedBySharedPaymentTokenIssuer struct {
	// Human-readable product name, e.g. "Card payments - Stripe fee".
	FeatureName string `json:"feature_name,omitempty"`
}

// Details for a fee charged by Stripe.
type V2CoreFeeEntryChargedByStripe struct {
	// Human-readable product name, e.g. "Card payments - Stripe fee".
	FeatureName string `json:"feature_name,omitempty"`
}

// The entity that assessed this fee.
type V2CoreFeeEntryChargedBy struct {
	// Details for a fee charged by a Connect application.
	Application *V2CoreFeeEntryChargedByApplication `json:"application,omitempty"`
	// Details for a fee charged by the payment network.
	Network *V2CoreFeeEntryChargedByNetwork `json:"network,omitempty"`
	// Details for a referral fee charged by a Shared Payment Token issuer.
	SharedPaymentTokenIssuer *V2CoreFeeEntryChargedBySharedPaymentTokenIssuer `json:"shared_payment_token_issuer,omitempty"`
	// Details for a fee charged by Stripe.
	Stripe *V2CoreFeeEntryChargedByStripe `json:"stripe,omitempty"`
	// The type of entity that charged this fee.
	Type V2CoreFeeEntryChargedByType `json:"type"`
}

// The usage event that caused this fee to be assessed.
type V2CoreFeeEntryIncurredBy struct {
	// The account that incurred the usage (may differ from the billing account).
	Account string `json:"account,omitempty"`
	// Public API object id, e.g. ch_xxx.
	ID string `json:"id"`
	// Timestamp of when the usage event occurred.
	OccurredAt time.Time `json:"occurred_at,omitempty"`
	// Public API object type: "charge", "payment", "refund", "dispute", "payout", etc.
	Type string `json:"type"`
}

// The tax amount calculated for this fee.
type V2CoreFeeEntryTaxAmount struct {
	// A lowercase alpha3 currency code like "usd".
	Currency Currency `json:"currency"`
	// In major units like "1.23" for 1.23 USD.
	Value string `json:"value"`
}

// The tax portion of the fee, if applicable.
type V2CoreFeeEntryTax struct {
	// The tax amount calculated for this fee.
	Amount *V2CoreFeeEntryTaxAmount `json:"amount"`
}

// A FeeEntry is an atomic record of an assessed fee. Its assessment attributes are
// immutable, while its FeeBatch association and derived status can change as the fee
// progresses through billing.
type V2CoreFeeEntry struct {
	APIResource
	// The fee amount.
	Amount *V2CoreFeeEntryAmount `json:"amount"`
	// The entity that assessed this fee.
	ChargedBy *V2CoreFeeEntryChargedBy `json:"charged_by"`
	// Timestamp of when this fee entry was created.
	Created time.Time `json:"created"`
	// The ID of the FeeBatch currently assigned to collect this fee, if any. If Stripe
	// cancels the assigned FeeBatch before billing, Stripe reassigns the FeeEntry to a
	// replacement FeeBatch. During reassociation, this field can temporarily continue
	// to reference the canceled FeeBatch.
	FeeBatch string `json:"fee_batch,omitempty"`
	// Unique identifier for the FeeEntry.
	ID string `json:"id"`
	// The usage event that caused this fee to be assessed.
	IncurredBy *V2CoreFeeEntryIncurredBy `json:"incurred_by"`
	// Has the value `true` if the object exists in live mode, or `false` if in test mode.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value of the object field.
	Object string `json:"object"`
	// The reason this fee entry was created.
	Reason V2CoreFeeEntryReason `json:"reason"`
	// The current billing status of the fee. Every FeeEntry eventually transitions
	// from `assessed` to `billed` when its associated FeeBatch is billed. While
	// `assessed`, its FeeBatch association can change if the assigned batch is canceled.
	// Once `billed`, the status and FeeBatch association are terminal.
	Status V2CoreFeeEntryStatus `json:"status"`
	// The tax portion of the fee, if applicable.
	Tax *V2CoreFeeEntryTax `json:"tax,omitempty"`
	// The category of this fee.
	Type V2CoreFeeEntryType `json:"type"`
}
