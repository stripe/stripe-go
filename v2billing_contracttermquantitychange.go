//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"github.com/shopspring/decimal"
	"time"
)

// A quantity change records the number of units of a licensed `recurring_price` term from a point in time. For example,
// if a customer starts with 50 seats and later adds 10 seats, the term has two quantity changes: 50 from the term's
// start, and 60 from the time that the customer added the seats.
type V2BillingContractTermQuantityChange struct {
	APIResource
	// The ID of the contract that the term belongs to.
	Contract string `json:"contract"`
	// Time at which the quantity change was created.
	Created time.Time `json:"created"`
	// The time from which `quantity` applies.
	EffectiveAt time.Time `json:"effective_at"`
	// Unique identifier for the quantity change.
	ID string `json:"id"`
	// Has the value `true` if the object exists in live mode or the value `false` if the object exists in test mode.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value of the object field.
	Object string `json:"object"`
	// The number of units from `effective_at`, as a decimal string. For example, `"60"` for 60 seats.
	Quantity decimal.Decimal `json:"quantity"`
	// The ID of the `recurring_price` term that the quantity change belongs to.
	Term string `json:"term"`
}
