//
//
// File generated from our OpenAPI spec
//
//

package stripe

// The type of data collected by the reader.
type TerminalReaderCollectedDataType string

// List of values that TerminalReaderCollectedDataType can take
const (
	TerminalReaderCollectedDataTypeMagstripe TerminalReaderCollectedDataType = "magstripe"
)

// Retrieve data collected using Reader hardware.
type TerminalReaderCollectedDataParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderCollectedDataParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieve data collected using Reader hardware.
type TerminalReaderCollectedDataRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderCollectedDataRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The magstripe data collected by the reader.
type TerminalReaderCollectedDataMagstripe struct {
	// The raw magstripe data collected by the reader.
	Data string `json:"data"`
}

// Returns data collected by Terminal readers. This data is only stored for 24 hours.
type TerminalReaderCollectedData struct {
	APIResource
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// The magstripe data collected by the reader.
	Magstripe *TerminalReaderCollectedDataMagstripe `json:"magstripe"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The type of data collected by the reader.
	Type TerminalReaderCollectedDataType `json:"type"`
}
