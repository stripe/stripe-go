//
//
// File generated from our OpenAPI spec
//
//

package stripe

// Lists a page of the account's outbound routes.
type V2CoreVaultOutboundRouteListParams struct {
	Params `form:"*"`
	// The maximum number of routes to return.
	Limit *int64 `form:"limit" json:"limit,omitempty"`
}

// The HTTP operation permitted by the route.
type V2CoreVaultOutboundRouteOperationParams struct {
	// The HTTP method.
	Type *string `form:"type" json:"type"`
}

// The card's CVC.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardCVCParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The card's zero-padded expiration month.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardExpiryMonthParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The card's zero-padded expiration year.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardExpiryYearParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The card number.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardNumberParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token's dynamic CVC.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramDynamicCVCParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The full-length network token cryptogram.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramTokenCryptogramParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// Network token cryptogram injections.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramParams struct {
	// The network token's dynamic CVC.
	DynamicCVC *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramDynamicCVCParams `form:"dynamic_cvc" json:"dynamic_cvc,omitempty"`
	// The full-length network token cryptogram.
	TokenCryptogram *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramTokenCryptogramParams `form:"token_cryptogram" json:"token_cryptogram,omitempty"`
}

// The electronic commerce indicator.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenElectronicCommerceIndicatorParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token's zero-padded expiration month.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryMonthParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token's zero-padded expiration year.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryYearParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token number.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenNumberParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// Stripe-managed network token injections. These take precedence over card
// injections at the same location. Stripe falls back to card details when
// it skips token injections.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenParams struct {
	// Network token cryptogram injections.
	Cryptogram *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramParams `form:"cryptogram" json:"cryptogram,omitempty"`
	// The electronic commerce indicator.
	ElectronicCommerceIndicator *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenElectronicCommerceIndicatorParams `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// The network token's zero-padded expiration month.
	ExpiryMonth *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryMonthParams `form:"expiry_month" json:"expiry_month,omitempty"`
	// The network token's zero-padded expiration year.
	ExpiryYear *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryYearParams `form:"expiry_year" json:"expiry_year,omitempty"`
	// The network token number.
	Number *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenNumberParams `form:"number" json:"number,omitempty"`
	// Whether to require a valid cryptogram. Defaults to `TRUE`.
	RequireCryptogram *string `form:"require_cryptogram" json:"require_cryptogram,omitempty"`
}

// Card injections.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCardParams struct {
	// The card's CVC.
	CVC *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardCVCParams `form:"cvc" json:"cvc,omitempty"`
	// The card's zero-padded expiration month.
	ExpiryMonth *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardExpiryMonthParams `form:"expiry_month" json:"expiry_month,omitempty"`
	// The card's zero-padded expiration year.
	ExpiryYear *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardExpiryYearParams `form:"expiry_year" json:"expiry_year,omitempty"`
	// The card number.
	Number *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardNumberParams `form:"number" json:"number,omitempty"`
	// Stripe-managed network token injections. These take precedence over card
	// injections at the same location. Stripe falls back to card details when
	// it skips token injections.
	StripeManagedNetworkToken *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardStripeManagedNetworkTokenParams `form:"stripe_managed_network_token" json:"stripe_managed_network_token,omitempty"`
}

// The CVC.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCVCValueParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// CVC token injections.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsCVCParams struct {
	// The CVC.
	Value *V2CoreVaultOutboundRouteRequestHandlingInjectionsCVCValueParams `form:"value" json:"value,omitempty"`
}

// The network token's dynamic CVC.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenCryptogramDynamicCVCParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The full-length network token cryptogram.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenCryptogramTokenCryptogramParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// Network token cryptogram injections.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenCryptogramParams struct {
	// The network token's dynamic CVC.
	DynamicCVC *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenCryptogramDynamicCVCParams `form:"dynamic_cvc" json:"dynamic_cvc,omitempty"`
	// The full-length network token cryptogram.
	TokenCryptogram *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenCryptogramTokenCryptogramParams `form:"token_cryptogram" json:"token_cryptogram,omitempty"`
}

// The electronic commerce indicator.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenElectronicCommerceIndicatorParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token's zero-padded expiration month.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenExpiryMonthParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token's zero-padded expiration year.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenExpiryYearParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token number.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenNumberParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// Network token injections.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenParams struct {
	// Network token cryptogram injections.
	Cryptogram *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenCryptogramParams `form:"cryptogram" json:"cryptogram,omitempty"`
	// The electronic commerce indicator.
	ElectronicCommerceIndicator *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenElectronicCommerceIndicatorParams `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// The network token's zero-padded expiration month.
	ExpiryMonth *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenExpiryMonthParams `form:"expiry_month" json:"expiry_month,omitempty"`
	// The network token's zero-padded expiration year.
	ExpiryYear *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenExpiryYearParams `form:"expiry_year" json:"expiry_year,omitempty"`
	// The network token number.
	Number *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenNumberParams `form:"number" json:"number,omitempty"`
	// Whether to require a valid cryptogram. Defaults to `TRUE`.
	RequireCryptogram *string `form:"require_cryptogram" json:"require_cryptogram,omitempty"`
}

// The authentication response.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureAuthenticationResponseParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The cryptogram.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureCryptogramParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The cryptogram algorithm.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureCryptogramAlgorithmParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The directory response.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureDirectoryResponseParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The directory server's transaction identifier.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureDsTransactionIDParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The electronic commerce indicator.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureElectronicCommerceIndicatorParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The protocol version.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureProtocolVersionParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// Token injections for 3D Secure.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureParams struct {
	// The authentication response.
	AuthenticationResponse *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureAuthenticationResponseParams `form:"authentication_response" json:"authentication_response,omitempty"`
	// The cryptogram.
	Cryptogram *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureCryptogramParams `form:"cryptogram" json:"cryptogram,omitempty"`
	// The cryptogram algorithm.
	CryptogramAlgorithm *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureCryptogramAlgorithmParams `form:"cryptogram_algorithm" json:"cryptogram_algorithm,omitempty"`
	// The directory response.
	DirectoryResponse *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureDirectoryResponseParams `form:"directory_response" json:"directory_response,omitempty"`
	// The directory server's transaction identifier.
	DsTransactionID *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureDsTransactionIDParams `form:"ds_transaction_id" json:"ds_transaction_id,omitempty"`
	// The electronic commerce indicator.
	ElectronicCommerceIndicator *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureElectronicCommerceIndicatorParams `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// The protocol version.
	ProtocolVersion *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureProtocolVersionParams `form:"protocol_version" json:"protocol_version,omitempty"`
}

// The bank account number.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsUSBankAccountAccountNumberParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The bank routing number.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsUSBankAccountRoutingNumberParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// US bank account injections.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsUSBankAccountParams struct {
	// The bank account number.
	AccountNumber *V2CoreVaultOutboundRouteRequestHandlingInjectionsUSBankAccountAccountNumberParams `form:"account_number" json:"account_number,omitempty"`
	// The bank routing number.
	RoutingNumber *V2CoreVaultOutboundRouteRequestHandlingInjectionsUSBankAccountRoutingNumberParams `form:"routing_number" json:"routing_number,omitempty"`
}

// Injections for the request body.
type V2CoreVaultOutboundRouteRequestHandlingInjectionsParams struct {
	// Card injections.
	Card *V2CoreVaultOutboundRouteRequestHandlingInjectionsCardParams `form:"card" json:"card,omitempty"`
	// CVC token injections.
	CVC *V2CoreVaultOutboundRouteRequestHandlingInjectionsCVCParams `form:"cvc" json:"cvc,omitempty"`
	// Network token injections.
	NetworkToken *V2CoreVaultOutboundRouteRequestHandlingInjectionsNetworkTokenParams `form:"network_token" json:"network_token,omitempty"`
	// Token injections for 3D Secure.
	ThreeDSecure *V2CoreVaultOutboundRouteRequestHandlingInjectionsThreeDSecureParams `form:"three_d_secure" json:"three_d_secure,omitempty"`
	// US bank account injections.
	USBankAccount *V2CoreVaultOutboundRouteRequestHandlingInjectionsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
}

// Optional configuration to transform the route's requests.
type V2CoreVaultOutboundRouteRequestHandlingParams struct {
	// Injections for the request body.
	Injections *V2CoreVaultOutboundRouteRequestHandlingInjectionsParams `form:"injections" json:"injections,omitempty"`
}

// Response body redactions. Omit or pass an empty list to return the response unchanged.
type V2CoreVaultOutboundRouteResponseHandlingRedactionParams struct {
	// Where to redact a value in the response body.
	Location *string `form:"location" json:"location"`
}

// Optional configuration to transform the destination's responses.
type V2CoreVaultOutboundRouteResponseHandlingParams struct {
	// Response body redactions. Omit or pass an empty list to return the response unchanged.
	Redactions []*V2CoreVaultOutboundRouteResponseHandlingRedactionParams `form:"redactions" json:"redactions,omitempty"`
}

// Creates an outbound route.
type V2CoreVaultOutboundRouteParams struct {
	Params `form:"*"`
	// The request and response body format.
	ContentType *string `form:"content_type" json:"content_type,omitempty"`
	// The destination hostname, without a scheme, port, path, or query string.
	Host *string `form:"host" json:"host,omitempty"`
	// A name for the route.
	Name *string `form:"name" json:"name,omitempty"`
	// The HTTP operation permitted by the route.
	Operation *V2CoreVaultOutboundRouteOperationParams `form:"operation" json:"operation,omitempty"`
	// Replaces the entire `request_handling` configuration.
	// Pass an empty object to remove the existing configuration.
	RequestHandling *V2CoreVaultOutboundRouteRequestHandlingParams `form:"request_handling" json:"request_handling,omitempty"`
	// Replaces the entire `response_handling` configuration.
	// Pass an empty object or an empty `redactions` list to remove the existing configuration.
	ResponseHandling *V2CoreVaultOutboundRouteResponseHandlingParams `form:"response_handling" json:"response_handling,omitempty"`
}

// The HTTP operation permitted by the route.
type V2CoreVaultOutboundRouteCreateOperationParams struct {
	// The HTTP method.
	Type *string `form:"type" json:"type"`
}

// The card's CVC.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardCVCParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The card's zero-padded expiration month.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardExpiryMonthParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The card's zero-padded expiration year.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardExpiryYearParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The card number.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardNumberParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token's dynamic CVC.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramDynamicCVCParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The full-length network token cryptogram.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramTokenCryptogramParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// Network token cryptogram injections.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramParams struct {
	// The network token's dynamic CVC.
	DynamicCVC *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramDynamicCVCParams `form:"dynamic_cvc" json:"dynamic_cvc,omitempty"`
	// The full-length network token cryptogram.
	TokenCryptogram *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramTokenCryptogramParams `form:"token_cryptogram" json:"token_cryptogram,omitempty"`
}

// The electronic commerce indicator.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenElectronicCommerceIndicatorParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token's zero-padded expiration month.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryMonthParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token's zero-padded expiration year.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryYearParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token number.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenNumberParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// Stripe-managed network token injections. These take precedence over card
// injections at the same location. Stripe falls back to card details when
// it skips token injections.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenParams struct {
	// Network token cryptogram injections.
	Cryptogram *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramParams `form:"cryptogram" json:"cryptogram,omitempty"`
	// The electronic commerce indicator.
	ElectronicCommerceIndicator *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenElectronicCommerceIndicatorParams `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// The network token's zero-padded expiration month.
	ExpiryMonth *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryMonthParams `form:"expiry_month" json:"expiry_month,omitempty"`
	// The network token's zero-padded expiration year.
	ExpiryYear *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryYearParams `form:"expiry_year" json:"expiry_year,omitempty"`
	// The network token number.
	Number *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenNumberParams `form:"number" json:"number,omitempty"`
	// Whether to require a valid cryptogram. Defaults to `TRUE`.
	RequireCryptogram *string `form:"require_cryptogram" json:"require_cryptogram,omitempty"`
}

// Card injections.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardParams struct {
	// The card's CVC.
	CVC *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardCVCParams `form:"cvc" json:"cvc,omitempty"`
	// The card's zero-padded expiration month.
	ExpiryMonth *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardExpiryMonthParams `form:"expiry_month" json:"expiry_month,omitempty"`
	// The card's zero-padded expiration year.
	ExpiryYear *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardExpiryYearParams `form:"expiry_year" json:"expiry_year,omitempty"`
	// The card number.
	Number *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardNumberParams `form:"number" json:"number,omitempty"`
	// Stripe-managed network token injections. These take precedence over card
	// injections at the same location. Stripe falls back to card details when
	// it skips token injections.
	StripeManagedNetworkToken *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardStripeManagedNetworkTokenParams `form:"stripe_managed_network_token" json:"stripe_managed_network_token,omitempty"`
}

// The CVC.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCVCValueParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// CVC token injections.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCVCParams struct {
	// The CVC.
	Value *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCVCValueParams `form:"value" json:"value,omitempty"`
}

// The network token's dynamic CVC.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenCryptogramDynamicCVCParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The full-length network token cryptogram.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenCryptogramTokenCryptogramParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// Network token cryptogram injections.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenCryptogramParams struct {
	// The network token's dynamic CVC.
	DynamicCVC *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenCryptogramDynamicCVCParams `form:"dynamic_cvc" json:"dynamic_cvc,omitempty"`
	// The full-length network token cryptogram.
	TokenCryptogram *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenCryptogramTokenCryptogramParams `form:"token_cryptogram" json:"token_cryptogram,omitempty"`
}

// The electronic commerce indicator.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenElectronicCommerceIndicatorParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token's zero-padded expiration month.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenExpiryMonthParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token's zero-padded expiration year.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenExpiryYearParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token number.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenNumberParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// Network token injections.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenParams struct {
	// Network token cryptogram injections.
	Cryptogram *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenCryptogramParams `form:"cryptogram" json:"cryptogram,omitempty"`
	// The electronic commerce indicator.
	ElectronicCommerceIndicator *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenElectronicCommerceIndicatorParams `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// The network token's zero-padded expiration month.
	ExpiryMonth *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenExpiryMonthParams `form:"expiry_month" json:"expiry_month,omitempty"`
	// The network token's zero-padded expiration year.
	ExpiryYear *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenExpiryYearParams `form:"expiry_year" json:"expiry_year,omitempty"`
	// The network token number.
	Number *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenNumberParams `form:"number" json:"number,omitempty"`
	// Whether to require a valid cryptogram. Defaults to `TRUE`.
	RequireCryptogram *string `form:"require_cryptogram" json:"require_cryptogram,omitempty"`
}

// The authentication response.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureAuthenticationResponseParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The cryptogram.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureCryptogramParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The cryptogram algorithm.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureCryptogramAlgorithmParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The directory response.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureDirectoryResponseParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The directory server's transaction identifier.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureDsTransactionIDParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The electronic commerce indicator.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureElectronicCommerceIndicatorParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The protocol version.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureProtocolVersionParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// Token injections for 3D Secure.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureParams struct {
	// The authentication response.
	AuthenticationResponse *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureAuthenticationResponseParams `form:"authentication_response" json:"authentication_response,omitempty"`
	// The cryptogram.
	Cryptogram *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureCryptogramParams `form:"cryptogram" json:"cryptogram,omitempty"`
	// The cryptogram algorithm.
	CryptogramAlgorithm *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureCryptogramAlgorithmParams `form:"cryptogram_algorithm" json:"cryptogram_algorithm,omitempty"`
	// The directory response.
	DirectoryResponse *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureDirectoryResponseParams `form:"directory_response" json:"directory_response,omitempty"`
	// The directory server's transaction identifier.
	DsTransactionID *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureDsTransactionIDParams `form:"ds_transaction_id" json:"ds_transaction_id,omitempty"`
	// The electronic commerce indicator.
	ElectronicCommerceIndicator *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureElectronicCommerceIndicatorParams `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// The protocol version.
	ProtocolVersion *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureProtocolVersionParams `form:"protocol_version" json:"protocol_version,omitempty"`
}

// The bank account number.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsUSBankAccountAccountNumberParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The bank routing number.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsUSBankAccountRoutingNumberParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// US bank account injections.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsUSBankAccountParams struct {
	// The bank account number.
	AccountNumber *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsUSBankAccountAccountNumberParams `form:"account_number" json:"account_number,omitempty"`
	// The bank routing number.
	RoutingNumber *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsUSBankAccountRoutingNumberParams `form:"routing_number" json:"routing_number,omitempty"`
}

// Injections for the request body.
type V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsParams struct {
	// Card injections.
	Card *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCardParams `form:"card" json:"card,omitempty"`
	// CVC token injections.
	CVC *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsCVCParams `form:"cvc" json:"cvc,omitempty"`
	// Network token injections.
	NetworkToken *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsNetworkTokenParams `form:"network_token" json:"network_token,omitempty"`
	// Token injections for 3D Secure.
	ThreeDSecure *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsThreeDSecureParams `form:"three_d_secure" json:"three_d_secure,omitempty"`
	// US bank account injections.
	USBankAccount *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
}

// Optional configuration to transform the route's requests.
type V2CoreVaultOutboundRouteCreateRequestHandlingParams struct {
	// Injections for the request body.
	Injections *V2CoreVaultOutboundRouteCreateRequestHandlingInjectionsParams `form:"injections" json:"injections,omitempty"`
}

// Response body redactions. Omit or pass an empty list to return the response unchanged.
type V2CoreVaultOutboundRouteCreateResponseHandlingRedactionParams struct {
	// Where to redact a value in the response body.
	Location *string `form:"location" json:"location"`
}

// Optional configuration to transform the destination's responses.
type V2CoreVaultOutboundRouteCreateResponseHandlingParams struct {
	// Response body redactions. Omit or pass an empty list to return the response unchanged.
	Redactions []*V2CoreVaultOutboundRouteCreateResponseHandlingRedactionParams `form:"redactions" json:"redactions,omitempty"`
}

// Creates an outbound route.
type V2CoreVaultOutboundRouteCreateParams struct {
	Params `form:"*"`
	// The request and response body format.
	ContentType *string `form:"content_type" json:"content_type"`
	// The destination hostname, without a scheme, port, path, or query string.
	Host *string `form:"host" json:"host"`
	// A name for the route.
	Name *string `form:"name" json:"name"`
	// The HTTP operation permitted by the route.
	Operation *V2CoreVaultOutboundRouteCreateOperationParams `form:"operation" json:"operation"`
	// Optional configuration to transform the route's requests.
	RequestHandling *V2CoreVaultOutboundRouteCreateRequestHandlingParams `form:"request_handling" json:"request_handling,omitempty"`
	// Optional configuration to transform the destination's responses.
	ResponseHandling *V2CoreVaultOutboundRouteCreateResponseHandlingParams `form:"response_handling" json:"response_handling,omitempty"`
}

// Deletes an outbound route.
type V2CoreVaultOutboundRouteDeleteParams struct {
	Params `form:"*"`
}

// Retrieves an outbound route by its resource ID.
type V2CoreVaultOutboundRouteRetrieveParams struct {
	Params `form:"*"`
}

// The HTTP operation permitted by the route.
type V2CoreVaultOutboundRouteUpdateOperationParams struct {
	// The HTTP method.
	Type *string `form:"type" json:"type"`
}

// The card's CVC.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardCVCParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The card's zero-padded expiration month.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardExpiryMonthParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The card's zero-padded expiration year.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardExpiryYearParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The card number.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardNumberParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token's dynamic CVC.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramDynamicCVCParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The full-length network token cryptogram.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramTokenCryptogramParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// Network token cryptogram injections.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramParams struct {
	// The network token's dynamic CVC.
	DynamicCVC *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramDynamicCVCParams `form:"dynamic_cvc" json:"dynamic_cvc,omitempty"`
	// The full-length network token cryptogram.
	TokenCryptogram *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramTokenCryptogramParams `form:"token_cryptogram" json:"token_cryptogram,omitempty"`
}

// The electronic commerce indicator.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenElectronicCommerceIndicatorParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token's zero-padded expiration month.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryMonthParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token's zero-padded expiration year.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryYearParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token number.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenNumberParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// Stripe-managed network token injections. These take precedence over card
// injections at the same location. Stripe falls back to card details when
// it skips token injections.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenParams struct {
	// Network token cryptogram injections.
	Cryptogram *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenCryptogramParams `form:"cryptogram" json:"cryptogram,omitempty"`
	// The electronic commerce indicator.
	ElectronicCommerceIndicator *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenElectronicCommerceIndicatorParams `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// The network token's zero-padded expiration month.
	ExpiryMonth *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryMonthParams `form:"expiry_month" json:"expiry_month,omitempty"`
	// The network token's zero-padded expiration year.
	ExpiryYear *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenExpiryYearParams `form:"expiry_year" json:"expiry_year,omitempty"`
	// The network token number.
	Number *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenNumberParams `form:"number" json:"number,omitempty"`
	// Whether to require a valid cryptogram. Defaults to `TRUE`.
	RequireCryptogram *string `form:"require_cryptogram" json:"require_cryptogram,omitempty"`
}

// Card injections.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardParams struct {
	// The card's CVC.
	CVC *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardCVCParams `form:"cvc" json:"cvc,omitempty"`
	// The card's zero-padded expiration month.
	ExpiryMonth *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardExpiryMonthParams `form:"expiry_month" json:"expiry_month,omitempty"`
	// The card's zero-padded expiration year.
	ExpiryYear *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardExpiryYearParams `form:"expiry_year" json:"expiry_year,omitempty"`
	// The card number.
	Number *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardNumberParams `form:"number" json:"number,omitempty"`
	// Stripe-managed network token injections. These take precedence over card
	// injections at the same location. Stripe falls back to card details when
	// it skips token injections.
	StripeManagedNetworkToken *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardStripeManagedNetworkTokenParams `form:"stripe_managed_network_token" json:"stripe_managed_network_token,omitempty"`
}

// The CVC.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCVCValueParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// CVC token injections.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCVCParams struct {
	// The CVC.
	Value *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCVCValueParams `form:"value" json:"value,omitempty"`
}

// The network token's dynamic CVC.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenCryptogramDynamicCVCParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The full-length network token cryptogram.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenCryptogramTokenCryptogramParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// Network token cryptogram injections.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenCryptogramParams struct {
	// The network token's dynamic CVC.
	DynamicCVC *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenCryptogramDynamicCVCParams `form:"dynamic_cvc" json:"dynamic_cvc,omitempty"`
	// The full-length network token cryptogram.
	TokenCryptogram *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenCryptogramTokenCryptogramParams `form:"token_cryptogram" json:"token_cryptogram,omitempty"`
}

// The electronic commerce indicator.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenElectronicCommerceIndicatorParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token's zero-padded expiration month.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenExpiryMonthParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token's zero-padded expiration year.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenExpiryYearParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The network token number.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenNumberParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// Network token injections.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenParams struct {
	// Network token cryptogram injections.
	Cryptogram *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenCryptogramParams `form:"cryptogram" json:"cryptogram,omitempty"`
	// The electronic commerce indicator.
	ElectronicCommerceIndicator *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenElectronicCommerceIndicatorParams `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// The network token's zero-padded expiration month.
	ExpiryMonth *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenExpiryMonthParams `form:"expiry_month" json:"expiry_month,omitempty"`
	// The network token's zero-padded expiration year.
	ExpiryYear *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenExpiryYearParams `form:"expiry_year" json:"expiry_year,omitempty"`
	// The network token number.
	Number *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenNumberParams `form:"number" json:"number,omitempty"`
	// Whether to require a valid cryptogram. Defaults to `TRUE`.
	RequireCryptogram *string `form:"require_cryptogram" json:"require_cryptogram,omitempty"`
}

// The authentication response.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureAuthenticationResponseParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The cryptogram.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureCryptogramParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The cryptogram algorithm.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureCryptogramAlgorithmParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The directory response.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureDirectoryResponseParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The directory server's transaction identifier.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureDsTransactionIDParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The electronic commerce indicator.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureElectronicCommerceIndicatorParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The protocol version.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureProtocolVersionParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// Token injections for 3D Secure.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureParams struct {
	// The authentication response.
	AuthenticationResponse *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureAuthenticationResponseParams `form:"authentication_response" json:"authentication_response,omitempty"`
	// The cryptogram.
	Cryptogram *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureCryptogramParams `form:"cryptogram" json:"cryptogram,omitempty"`
	// The cryptogram algorithm.
	CryptogramAlgorithm *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureCryptogramAlgorithmParams `form:"cryptogram_algorithm" json:"cryptogram_algorithm,omitempty"`
	// The directory response.
	DirectoryResponse *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureDirectoryResponseParams `form:"directory_response" json:"directory_response,omitempty"`
	// The directory server's transaction identifier.
	DsTransactionID *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureDsTransactionIDParams `form:"ds_transaction_id" json:"ds_transaction_id,omitempty"`
	// The electronic commerce indicator.
	ElectronicCommerceIndicator *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureElectronicCommerceIndicatorParams `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// The protocol version.
	ProtocolVersion *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureProtocolVersionParams `form:"protocol_version" json:"protocol_version,omitempty"`
}

// The bank account number.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsUSBankAccountAccountNumberParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// The bank routing number.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsUSBankAccountRoutingNumberParams struct {
	// Where to inject the value in the request body.
	Location *string `form:"location" json:"location"`
}

// US bank account injections.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsUSBankAccountParams struct {
	// The bank account number.
	AccountNumber *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsUSBankAccountAccountNumberParams `form:"account_number" json:"account_number,omitempty"`
	// The bank routing number.
	RoutingNumber *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsUSBankAccountRoutingNumberParams `form:"routing_number" json:"routing_number,omitempty"`
}

// Injections for the request body.
type V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsParams struct {
	// Card injections.
	Card *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCardParams `form:"card" json:"card,omitempty"`
	// CVC token injections.
	CVC *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsCVCParams `form:"cvc" json:"cvc,omitempty"`
	// Network token injections.
	NetworkToken *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsNetworkTokenParams `form:"network_token" json:"network_token,omitempty"`
	// Token injections for 3D Secure.
	ThreeDSecure *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsThreeDSecureParams `form:"three_d_secure" json:"three_d_secure,omitempty"`
	// US bank account injections.
	USBankAccount *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
}

// Replaces the entire `request_handling` configuration.
// Pass an empty object to remove the existing configuration.
type V2CoreVaultOutboundRouteUpdateRequestHandlingParams struct {
	// Injections for the request body.
	Injections *V2CoreVaultOutboundRouteUpdateRequestHandlingInjectionsParams `form:"injections" json:"injections,omitempty"`
}

// Response body redactions. Omit or pass an empty list to return the response unchanged.
type V2CoreVaultOutboundRouteUpdateResponseHandlingRedactionParams struct {
	// Where to redact a value in the response body.
	Location *string `form:"location" json:"location"`
}

// Replaces the entire `response_handling` configuration.
// Pass an empty object or an empty `redactions` list to remove the existing configuration.
type V2CoreVaultOutboundRouteUpdateResponseHandlingParams struct {
	// Response body redactions. Omit or pass an empty list to return the response unchanged.
	Redactions []*V2CoreVaultOutboundRouteUpdateResponseHandlingRedactionParams `form:"redactions" json:"redactions,omitempty"`
}

// Updates an outbound route. Omitted fields remain unchanged.
type V2CoreVaultOutboundRouteUpdateParams struct {
	Params `form:"*"`
	// The request and response body format.
	ContentType *string `form:"content_type" json:"content_type,omitempty"`
	// The destination hostname, without a scheme, port, path, or query string.
	Host *string `form:"host" json:"host,omitempty"`
	// A name for the route.
	Name *string `form:"name" json:"name,omitempty"`
	// The HTTP operation permitted by the route.
	Operation *V2CoreVaultOutboundRouteUpdateOperationParams `form:"operation" json:"operation,omitempty"`
	// Replaces the entire `request_handling` configuration.
	// Pass an empty object to remove the existing configuration.
	RequestHandling *V2CoreVaultOutboundRouteUpdateRequestHandlingParams `form:"request_handling" json:"request_handling,omitempty"`
	// Replaces the entire `response_handling` configuration.
	// Pass an empty object or an empty `redactions` list to remove the existing configuration.
	ResponseHandling *V2CoreVaultOutboundRouteUpdateResponseHandlingParams `form:"response_handling" json:"response_handling,omitempty"`
}
