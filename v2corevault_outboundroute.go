//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "time"

// The request and response body format.
type V2CoreVaultOutboundRouteContentType string

// List of values that V2CoreVaultOutboundRouteContentType can take
const (
	V2CoreVaultOutboundRouteContentTypeFORMURLENCODED V2CoreVaultOutboundRouteContentType = "FORM_URLENCODED"
	V2CoreVaultOutboundRouteContentTypeJSON           V2CoreVaultOutboundRouteContentType = "JSON"
	V2CoreVaultOutboundRouteContentTypeXML            V2CoreVaultOutboundRouteContentType = "XML"
)

// The HTTP method.
type V2CoreVaultOutboundRouteOperationType string

// List of values that V2CoreVaultOutboundRouteOperationType can take
const (
	V2CoreVaultOutboundRouteOperationTypePOST V2CoreVaultOutboundRouteOperationType = "POST"
)

// Whether to require a valid cryptogram. Defaults to `TRUE`.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenRequireCryptogram string

// List of values that V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenRequireCryptogram can take
const (
	V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenRequireCryptogramFALSE V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenRequireCryptogram = "FALSE"
	V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenRequireCryptogramTRUE  V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenRequireCryptogram = "TRUE"
)

// Whether to require a valid cryptogram. Defaults to `TRUE`.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenRequireCryptogram string

// List of values that V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenRequireCryptogram can take
const (
	V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenRequireCryptogramFALSE V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenRequireCryptogram = "FALSE"
	V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenRequireCryptogramTRUE  V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenRequireCryptogram = "TRUE"
)

// The HTTP operation permitted by the route.
type V2CoreVaultOutboundRouteOperation struct {
	// The HTTP method.
	Type V2CoreVaultOutboundRouteOperationType `json:"type"`
}

// The card's CVC.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardCVC struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The card's zero-padded expiration month.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardExpiryMonth struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The card's zero-padded expiration year.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardExpiryYear struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The card number.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardNumber struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The network token's dynamic CVC.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramDynamicCVC struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The full-length network token cryptogram.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramTokenCryptogram struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// Network token cryptogram injections.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogram struct {
	// The network token's dynamic CVC.
	DynamicCVC *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramDynamicCVC `json:"dynamic_cvc,omitempty"`
	// The full-length network token cryptogram.
	TokenCryptogram *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramTokenCryptogram `json:"token_cryptogram,omitempty"`
}

// The electronic commerce indicator.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenElectronicCommerceIndicator struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The network token's zero-padded expiration month.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryMonth struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The network token's zero-padded expiration year.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryYear struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The network token number.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenNumber struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// Stripe-managed network token injections. These take precedence over card
// injections at the same location. Stripe falls back to card details when
// it skips token injections.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkToken struct {
	// Network token cryptogram injections.
	Cryptogram *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogram `json:"cryptogram,omitempty"`
	// The electronic commerce indicator.
	ElectronicCommerceIndicator *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenElectronicCommerceIndicator `json:"electronic_commerce_indicator,omitempty"`
	// The network token's zero-padded expiration month.
	ExpiryMonth *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryMonth `json:"expiry_month,omitempty"`
	// The network token's zero-padded expiration year.
	ExpiryYear *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryYear `json:"expiry_year,omitempty"`
	// The network token number.
	Number *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenNumber `json:"number,omitempty"`
	// Whether to require a valid cryptogram. Defaults to `TRUE`.
	RequireCryptogram V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenRequireCryptogram `json:"require_cryptogram,omitempty"`
}

// Card injections.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCard struct {
	// The card's CVC.
	CVC *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardCVC `json:"cvc,omitempty"`
	// The card's zero-padded expiration month.
	ExpiryMonth *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardExpiryMonth `json:"expiry_month,omitempty"`
	// The card's zero-padded expiration year.
	ExpiryYear *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardExpiryYear `json:"expiry_year,omitempty"`
	// The card number.
	Number *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardNumber `json:"number,omitempty"`
	// Stripe-managed network token injections. These take precedence over card
	// injections at the same location. Stripe falls back to card details when
	// it skips token injections.
	StripeManagedNetworkToken *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkToken `json:"stripe_managed_network_token,omitempty"`
}

// The CVC.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCVCValue struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// CVC token injections.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCVC struct {
	// The CVC.
	Value *V2CoreVaultOutboundRouteRequestHandlingInjectionsCVCValue `json:"value,omitempty"`
}

// The network token's dynamic CVC.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenCryptogramDynamicCVC struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The full-length network token cryptogram.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenCryptogramTokenCryptogram struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// Network token cryptogram injections.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenCryptogram struct {
	// The network token's dynamic CVC.
	DynamicCVC *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenCryptogramDynamicCVC `json:"dynamic_cvc,omitempty"`
	// The full-length network token cryptogram.
	TokenCryptogram *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenCryptogramTokenCryptogram `json:"token_cryptogram,omitempty"`
}

// The electronic commerce indicator.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenElectronicCommerceIndicator struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The network token's zero-padded expiration month.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenExpiryMonth struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The network token's zero-padded expiration year.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenExpiryYear struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The network token number.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenNumber struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// Network token injections.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkToken struct {
	// Network token cryptogram injections.
	Cryptogram *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenCryptogram `json:"cryptogram,omitempty"`
	// The electronic commerce indicator.
	ElectronicCommerceIndicator *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenElectronicCommerceIndicator `json:"electronic_commerce_indicator,omitempty"`
	// The network token's zero-padded expiration month.
	ExpiryMonth *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenExpiryMonth `json:"expiry_month,omitempty"`
	// The network token's zero-padded expiration year.
	ExpiryYear *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenExpiryYear `json:"expiry_year,omitempty"`
	// The network token number.
	Number *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenNumber `json:"number,omitempty"`
	// Whether to require a valid cryptogram. Defaults to `TRUE`.
	RequireCryptogram V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenRequireCryptogram `json:"require_cryptogram,omitempty"`
}

// The authentication response.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureAuthenticationResponse struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The cryptogram.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureCryptogram struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The cryptogram algorithm.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureCryptogramAlgorithm struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The directory response.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureDirectoryResponse struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The directory server's transaction identifier.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureDsTransactionID struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The electronic commerce indicator.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureElectronicCommerceIndicator struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The protocol version.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureProtocolVersion struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// Token injections for 3D Secure.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecure struct {
	// The authentication response.
	AuthenticationResponse *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureAuthenticationResponse `json:"authentication_response,omitempty"`
	// The cryptogram.
	Cryptogram *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureCryptogram `json:"cryptogram,omitempty"`
	// The cryptogram algorithm.
	CryptogramAlgorithm *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureCryptogramAlgorithm `json:"cryptogram_algorithm,omitempty"`
	// The directory response.
	DirectoryResponse *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureDirectoryResponse `json:"directory_response,omitempty"`
	// The directory server's transaction identifier.
	DsTransactionID *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureDsTransactionID `json:"ds_transaction_id,omitempty"`
	// The electronic commerce indicator.
	ElectronicCommerceIndicator *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureElectronicCommerceIndicator `json:"electronic_commerce_indicator,omitempty"`
	// The protocol version.
	ProtocolVersion *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureProtocolVersion `json:"protocol_version,omitempty"`
}

// The bank account number.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsUSBankAccountAccountNumber struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// The bank routing number.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsUSBankAccountRoutingNumber struct {
	// Where to inject the value in the request body.
	Location string `json:"location"`
}

// US bank account injections.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsUSBankAccount struct {
	// The bank account number.
	AccountNumber *V2CoreVaultOutboundRouteRequestHandlingInjectionsUSBankAccountAccountNumber `json:"account_number,omitempty"`
	// The bank routing number.
	RoutingNumber *V2CoreVaultOutboundRouteRequestHandlingInjectionsUSBankAccountRoutingNumber `json:"routing_number,omitempty"`
}

// Injections for the request body.
type V2CoreVaultOutboundRouteRequestHandlingInjections struct {
	// Card injections.
	Card *V2CoreVaultOutboundRouteRequestHandlingInjectionsCard `json:"card,omitempty"`
	// CVC token injections.
	CVC *V2CoreVaultOutboundRouteRequestHandlingInjectionsCVC `json:"cvc,omitempty"`
	// Network token injections.
	NetworkToken *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkToken `json:"network_token,omitempty"`
	// Token injections for 3D Secure.
	ThreeDSecure *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecure `json:"three_d_secure,omitempty"`
	// US bank account injections.
	USBankAccount *V2CoreVaultOutboundRouteRequestHandlingInjectionsUSBankAccount `json:"us_bank_account,omitempty"`
}

// Optional configuration to transform the route's requests.
type V2CoreVaultOutboundRouteRequestHandling struct {
	// Injections for the request body.
	Injections *V2CoreVaultOutboundRouteRequestHandlingInjections `json:"injections,omitempty"`
}

// Response body redactions. Omit or pass an empty list to return the response unchanged.
type V2CoreVaultOutboundRouteResponseHandlingRedaction struct {
	// Where to redact a value in the response body.
	Location string `json:"location"`
}

// Optional configuration to transform the destination's responses.
type V2CoreVaultOutboundRouteResponseHandling struct {
	// Response body redactions. Omit or pass an empty list to return the response unchanged.
	Redactions []*V2CoreVaultOutboundRouteResponseHandlingRedaction `json:"redactions,omitempty"`
}

// An OutboundRoute configures a destination for the [outbound proxy](https://docs.stripe.com/payments/outbound-proxy),
// including where Stripe injects vaulted credentials and redacts response fields.
type V2CoreVaultOutboundRoute struct {
	APIResource
	// The request and response body format.
	ContentType V2CoreVaultOutboundRouteContentType `json:"content_type"`
	// Created timestamp.
	Created time.Time `json:"created"`
	// The destination hostname, without a scheme, port, path, or query string.
	Host string `json:"host"`
	// Unique identifier for the route.
	ID string `json:"id"`
	// Has the value `true` if the object exists in live mode or the value `false` if the object exists in test mode.
	Livemode bool `json:"livemode"`
	// A name for the route.
	Name string `json:"name"`
	// String representing the object's type. Objects of the same type share the same value of the object field.
	Object string `json:"object"`
	// The HTTP operation permitted by the route.
	Operation *V2CoreVaultOutboundRouteOperation `json:"operation"`
	// The Stripe-generated URL for making outbound requests through this route.
	ProxyURL string `json:"proxy_url"`
	// Optional configuration to transform the route's requests.
	RequestHandling *V2CoreVaultOutboundRouteRequestHandling `json:"request_handling,omitempty"`
	// Optional configuration to transform the destination's responses.
	ResponseHandling *V2CoreVaultOutboundRouteResponseHandling `json:"response_handling,omitempty"`
}
