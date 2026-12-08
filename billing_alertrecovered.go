//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "github.com/shopspring/decimal"

// The aggregation period for which this alert recovered
type BillingAlertRecoveredAggregationPeriod struct {
	// End time of the aggregation period
	EndsAt int64 `json:"ends_at"`
	// Start time of the aggregation period
	StartsAt int64 `json:"starts_at"`
}
type BillingAlertRecovered struct {
	// The aggregation period for which this alert recovered
	AggregationPeriod *BillingAlertRecoveredAggregationPeriod `json:"aggregation_period,omitempty"`
	// A billing alert is a resource that notifies you when a certain usage threshold on a meter is crossed. For example, you might create a billing alert to notify you when a certain user made 100 API requests.
	Alert *BillingAlert `json:"alert"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Currency for the threshold value
	Currency Currency `json:"currency,omitempty"`
	// ID of customer for which the alert recovered
	Customer string `json:"customer"`
	// Custom pricing unit for the threshold value
	CustomPricingUnit string `json:"custom_pricing_unit,omitempty"`
	// External customer ID for the customer for which the alert recovered
	ExternalCustomerID string `json:"external_customer_id,omitempty"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The value at which the alert recovered
	Value decimal.Decimal `json:"value"`
}
