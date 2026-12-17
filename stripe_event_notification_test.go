package stripe

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"reflect"
	"testing"

	assert "github.com/stretchr/testify/require"
)

const testWebhookSecret = "whsec_test_secret"

// Test helper to generate a valid webhook signature
func generateTestSignature(payload string) string {
	signedPayload := GenerateTestSignedPayload(&UnsignedPayload{
		Payload: []byte(payload),
		Secret:  testWebhookSecret,
	})
	return signedPayload.Header
}

// Test payloads
func v1BillingMeterPayload() string {
	return `{
		"id": "evt_123",
		"object": "v2.core.event",
		"type": "v1.billing.meter.error_report_triggered",
		"livemode": false,
		"created": "2022-02-15T00:27:45.330Z",
		"context": "event_context_456",
		"related_object": {
			"id": "mtr_123",
			"type": "billing.meter",
			"url": "/v1/billing/meters/mtr_123"
		}
	}`
}

func v1BillingMeterNoMeterFoundPayload() string {
	return `{
		"id": "evt_456",
		"object": "v2.core.event",
		"type": "v1.billing.meter.no_meter_found",
		"livemode": false,
		"created": "2022-02-15T00:27:45.330Z",
		"context": "event_context_789"
	}`
}

func v1BillingMeterPayloadWithNilContext() string {
	return `{
		"id": "evt_789",
		"object": "v2.core.event",
		"type": "v1.billing.meter.error_report_triggered",
		"livemode": false,
		"created": "2022-02-15T00:27:45.330Z",
		"context": null,
		"related_object": {
			"id": "mtr_456",
			"type": "billing.meter",
			"url": "/v1/billing/meters/mtr_456"
		}
	}`
}

func unknownEventPayload() string {
	return `{
		"id": "evt_unknown",
		"object": "v2.core.event",
		"type": "llama.created",
		"livemode": false,
		"created": "2022-02-15T00:27:45.330Z",
		"context": "event_context_unknown",
		"related_object": {
			"id": "llama_123",
			"type": "llama",
			"url": "/v1/llamas/llama_123"
		}
	}`
}

// Test: Event is routed to registered handler
func TestEventHandler_RoutesEventToRegisteredHandler(t *testing.T) {
	// Setup
	config := &BackendConfig{StripeContext: String("original_context_123")}
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(config)))

	var unhandledCalled bool
	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		unhandledCalled = true
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	var handlerCalled bool
	var receivedEvent *V1BillingMeterErrorReportTriggeredEventNotification
	var receivedClient *Client

	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		handlerCalled = true
		receivedEvent = event
		receivedClient = client
		return nil
	}

	err := handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	// Execute
	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err = handler.Handle(context.TODO(), []byte(payload), sigHeader)

	// Assert
	assert.NoError(t, err)
	assert.True(t, handlerCalled, "Handler should have been called")
	assert.NotNil(t, receivedEvent, "Handler should have received event")
	assert.Equal(t, "v1.billing.meter.error_report_triggered", receivedEvent.Type)
	assert.Equal(t, "evt_123", receivedEvent.ID)
	assert.Equal(t, "mtr_123", receivedEvent.RelatedObject.ID)
	assert.NotNil(t, receivedClient, "Handler should have received client")
	assert.False(t, unhandledCalled, "Unhandled handler should not be called")
}

// Test: Different events route to correct handlers
func TestEventHandler_RoutesDifferentEventsToCorrectHandlers(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	var unhandledCalled bool
	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		unhandledCalled = true
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	var billingCallbackCalled, noMeterCallbackCalled bool
	var billingEvent *V1BillingMeterErrorReportTriggeredEventNotification
	var noMeterEvent *V1BillingMeterNoMeterFoundEventNotification

	billingCallback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		billingCallbackCalled = true
		billingEvent = event
		return nil
	}

	noMeterCallback := func(ctx context.Context, event *V1BillingMeterNoMeterFoundEventNotification, client *Client) error {
		noMeterCallbackCalled = true
		noMeterEvent = event
		return nil
	}

	err := handler.OnV1BillingMeterErrorReportTriggered(billingCallback)
	assert.NoError(t, err)
	err = handler.OnV1BillingMeterNoMeterFound(noMeterCallback)
	assert.NoError(t, err)

	// Execute first event
	payload1 := v1BillingMeterPayload()
	sigHeader1 := generateTestSignature(payload1)
	err = handler.Handle(context.TODO(), []byte(payload1), sigHeader1)
	assert.NoError(t, err)

	// Execute second event
	payload2 := v1BillingMeterNoMeterFoundPayload()
	sigHeader2 := generateTestSignature(payload2)
	err = handler.Handle(context.TODO(), []byte(payload2), sigHeader2)
	assert.NoError(t, err)

	// Assert
	assert.True(t, billingCallbackCalled, "Billing handler should have been called")
	assert.True(t, noMeterCallbackCalled, "NoMeter handler should have been called")
	assert.Equal(t, "v1.billing.meter.error_report_triggered", billingEvent.Type)
	assert.Equal(t, "v1.billing.meter.no_meter_found", noMeterEvent.Type)
	assert.False(t, unhandledCalled, "Unhandled handler should not be called")
}

// Test: Handler receives correct runtime type
func TestEventHandler_HandlerReceivesCorrectRuntimeType(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	var receivedEvent *V1BillingMeterErrorReportTriggeredEventNotification
	var receivedClient *Client

	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		receivedEvent = event
		receivedClient = client
		return nil
	}

	err := handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err = handler.Handle(context.TODO(), []byte(payload), sigHeader)

	assert.NoError(t, err)
	assert.NotNil(t, receivedEvent)
	assert.Equal(t, "v1.billing.meter.error_report_triggered", receivedEvent.Type)
	assert.Equal(t, "evt_123", receivedEvent.ID)
	assert.Equal(t, "mtr_123", receivedEvent.RelatedObject.ID)
	assert.NotNil(t, receivedClient)
}

// Test: Cannot register handler after handling
func TestEventHandler_CannotRegisterHandlerAfterHandling(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		return nil
	}

	err := handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err = handler.Handle(context.TODO(), []byte(payload), sigHeader)
	assert.NoError(t, err)

	// Try to register another handler after handling
	callback2 := func(ctx context.Context, event *V1BillingMeterNoMeterFoundEventNotification, client *Client) error {
		return nil
	}

	err = handler.OnV1BillingMeterNoMeterFound(callback2)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot register new callbacks after an event has been handled")
}

// Test: Cannot register duplicate handler
func TestEventHandler_CannotRegisterDuplicateHandler(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	callback1 := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		return nil
	}

	callback2 := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		return nil
	}

	err := handler.OnV1BillingMeterErrorReportTriggered(callback1)
	assert.NoError(t, err)

	err = handler.OnV1BillingMeterErrorReportTriggered(callback2)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), `callback for event type "v1.billing.meter.error_report_triggered" is already registered`)
}

// Test: Handler uses event stripe context
func TestEventHandler_HandlerUsesEventStripeContext(t *testing.T) {
	config := &BackendConfig{StripeContext: String("original_context_123")}
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(config)))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	var receivedContext *string

	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		receivedContext = client.backends.config.StripeContext
		return nil
	}

	err := handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	// Verify original context
	assert.Equal(t, "original_context_123", *client.backends.config.StripeContext)

	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err = handler.Handle(context.TODO(), []byte(payload), sigHeader)
	assert.NoError(t, err)

	// Assert handler received event context
	assert.NotNil(t, receivedContext)
	assert.Equal(t, "event_context_456", *receivedContext)
}

// Test: Stripe context restored after handler success
func TestEventHandler_StripeContextRestoredAfterHandlerSuccess(t *testing.T) {
	config := &BackendConfig{StripeContext: String("original_context_123")}
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(config)))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		// Verify context is event context during handler
		assert.Equal(t, "event_context_456", *client.backends.config.StripeContext)
		return nil
	}

	err := handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	// Verify original context before handle
	assert.Equal(t, "original_context_123", *client.backends.config.StripeContext)

	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err = handler.Handle(context.TODO(), []byte(payload), sigHeader)
	assert.NoError(t, err)

	// Verify original client context is unchanged after handle
	assert.Equal(t, "original_context_123", *client.backends.config.StripeContext)
}

// Test: Stripe context restored after handler error
func TestEventHandler_StripeContextRestoredAfterHandlerError(t *testing.T) {
	config := &BackendConfig{StripeContext: String("original_context_123")}
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(config)))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		// Verify context is event context during handler
		assert.Equal(t, "event_context_456", *client.backends.config.StripeContext)
		// Return an error
		return fmt.Errorf("handler error")
	}

	err := handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	// Verify original context before handle
	assert.Equal(t, "original_context_123", *client.backends.config.StripeContext)

	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err = handler.Handle(context.TODO(), []byte(payload), sigHeader)
	assert.Error(t, err) // Handler returned an error

	// Verify original client context is unchanged after handler error
	assert.Equal(t, "original_context_123", *client.backends.config.StripeContext)
}

// Test: Stripe context set to nil when event has no context
func TestEventHandler_StripeContextSetToNilWhenEventHasNoContext(t *testing.T) {
	config := &BackendConfig{StripeContext: String("original_context_123")}
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(config)))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	var receivedContext *string
	var receivedContextWasChecked bool

	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		receivedContext = client.backends.config.StripeContext
		receivedContextWasChecked = true
		return nil
	}

	err := handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	// Verify original context
	assert.Equal(t, "original_context_123", *client.backends.config.StripeContext)

	payload := v1BillingMeterPayloadWithNilContext()
	sigHeader := generateTestSignature(payload)
	err = handler.Handle(context.TODO(), []byte(payload), sigHeader)
	assert.NoError(t, err)

	// Assert handler received nil context
	assert.True(t, receivedContextWasChecked)
	assert.Nil(t, receivedContext)

	// Verify original client context is unchanged
	assert.Equal(t, "original_context_123", *client.backends.config.StripeContext)
}

// Test: Unknown event Oout
func TestEventHandler_UnknownEventRoutesToOnUnhandled(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	var unhandledCalled bool
	var unhandledEvent EventNotificationContainer
	var unhandledClient *Client
	var unhandledDetails UnhandledNotificationDetails

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		unhandledCalled = true
		unhandledEvent = notif
		unhandledClient = client
		unhandledDetails = details
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	payload := unknownEventPayload()
	sigHeader := generateTestSignature(payload)
	err := handler.Handle(context.TODO(), []byte(payload), sigHeader)

	assert.NoError(t, err)
	assert.True(t, unhandledCalled, "Unhandled handler should have been called")
	assert.NotNil(t, unhandledEvent)

	// Check if it's an UnknownEventNotification
	_, isUnknown := unhandledEvent.(*UnknownEventNotification)
	assert.True(t, isUnknown, "Event should be UnknownEventNotification")

	assert.Equal(t, "llama.created", unhandledEvent.GetEventNotification().Type)
	assert.NotNil(t, unhandledClient)
	assert.False(t, unhandledDetails.IsKnownEventType, "Unknown event should have IsKnownEventType=false")
}

// Test: Known unregistered event Oout
func TestEventHandler_KnownUnregisteredEventRoutesToOnUnhandled(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	var unhandledCalled bool
	var unhandledEvent EventNotificationContainer
	var unhandledClient *Client
	var unhandledDetails UnhandledNotificationDetails

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		unhandledCalled = true
		unhandledEvent = notif
		unhandledClient = client
		unhandledDetails = details
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	// Don't register a handler for this known event type
	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err := handler.Handle(context.TODO(), []byte(payload), sigHeader)

	assert.NoError(t, err)
	assert.True(t, unhandledCalled, "Unhandled handler should have been called")
	assert.NotNil(t, unhandledEvent)

	// Check if it's a known event type
	_, isKnown := unhandledEvent.(*V1BillingMeterErrorReportTriggeredEventNotification)
	assert.True(t, isKnown, "Event should be V1BillingMeterErrorReportTriggeredEventNotification")

	assert.Equal(t, "v1.billing.meter.error_report_triggered", unhandledEvent.GetEventNotification().Type)
	assert.NotNil(t, unhandledClient)
	assert.True(t, unhandledDetails.IsKnownEventType, "Known event should have IsKnownEventType=true")
}

// Test: Registered event does Oot
func TestEventHandler_RegisteredEventDoesNotCallOnUnhandled(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	var unhandledCalled bool
	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		unhandledCalled = true
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	var callbackCalled bool
	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		callbackCalled = true
		return nil
	}

	err := handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err = handler.Handle(context.TODO(), []byte(payload), sigHeader)

	assert.NoError(t, err)
	assert.True(t, callbackCalled, "Handler should have been called")
	assert.False(t, unhandledCalled, "Unhandled handler should not be called")
}

// Test: Handler client retains configuration
func TestEventHandler_HandlerClientRetainsConfiguration(t *testing.T) {
	apiKey := "sk_test_custom_key"
	config := &BackendConfig{StripeContext: String("original_context_xyz")}
	client := NewClient(apiKey, WithBackends(NewBackendsWithConfig(config)))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	var receivedAPIKey string
	var receivedContext *string

	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		receivedAPIKey = *client.key
		receivedContext = client.backends.config.StripeContext
		return nil
	}

	err := handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err = handler.Handle(context.TODO(), []byte(payload), sigHeader)

	assert.NoError(t, err)
	assert.Equal(t, apiKey, receivedAPIKey, "Handler should receive client with original API key")
	assert.Equal(t, "event_context_456", *receivedContext, "Handler should receive event context")
	assert.Equal(t, "original_context_xyz", *client.backends.config.StripeContext, "Original client context should be unchanged")
}

// Test: on_unhandled receives correct info for unknown
func TestEventHandler_OnUnhandledReceivesCorrectInfoForUnknown(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	var details UnhandledNotificationDetails
	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, d UnhandledNotificationDetails) error {
		details = d
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	payload := unknownEventPayload()
	sigHeader := generateTestSignature(payload)
	err := handler.Handle(context.TODO(), []byte(payload), sigHeader)

	assert.NoError(t, err)
	assert.False(t, details.IsKnownEventType)
}

// Test: on_unhandled receives correct info for known unregistered
func TestEventHandler_OnUnhandledReceivesCorrectInfoForKnownUnregistered(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	var details UnhandledNotificationDetails
	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, d UnhandledNotificationDetails) error {
		details = d
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err := handler.Handle(context.TODO(), []byte(payload), sigHeader)

	assert.NoError(t, err)
	assert.True(t, details.IsKnownEventType)
}

// Test: Validates webhook signature
func TestEventHandler_ValidatesWebhookSignature(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	payload := v1BillingMeterPayload()
	err := handler.Handle(context.TODO(), []byte(payload), "invalid_signature")

	assert.Error(t, err)
	// Check if error is related to signature verification
	assert.Contains(t, err.Error(), "Stripe-Signature")
}

func TestParseEventNotification_ReturnsVerifiedNotificationWhenPayloadChangesDuringVerification(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))
	signed := []byte(v1BillingMeterPayload())
	replacement := bytes.Replace(signed, []byte("evt_123"), []byte("evt_789"), 1)
	sigHeader := generateTestSignature(string(signed))
	payload := bytes.Clone(signed)
	overwritePayloadDuringVerification(t, payload, replacement)

	notif, err := client.ParseEventNotification(payload, sigHeader, testWebhookSecret)

	assert.NoError(t, err)
	assert.Equal(t, replacement, payload)
	assert.Equal(t, "evt_123", notif.GetEventNotification().ID)
}

func TestParseEventNotification_RejectsReplacementPayload(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))
	signed := []byte(v1BillingMeterPayload())
	replacement := bytes.Replace(signed, []byte("evt_123"), []byte("evt_789"), 1)
	sigHeader := generateTestSignature(string(signed))

	_, err := client.ParseEventNotification(replacement, sigHeader, testWebhookSecret)

	assert.ErrorIs(t, err, ErrWebhookNoValidSignature)
}

func TestEventHandler_DispatchesVerifiedNotificationWhenPayloadChangesDuringVerification(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))
	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}
	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)
	var receivedIDs []string
	err := handler.OnV1BillingMeterErrorReportTriggered(func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		receivedIDs = append(receivedIDs, event.ID)
		return nil
	})
	assert.NoError(t, err)

	signed := []byte(v1BillingMeterPayload())
	replacement := bytes.Replace(signed, []byte("evt_123"), []byte("evt_789"), 1)
	sigHeader := generateTestSignature(string(signed))
	payload := bytes.Clone(signed)
	overwritePayloadDuringVerification(t, payload, replacement)

	err = handler.Handle(context.TODO(), payload, sigHeader)

	assert.NoError(t, err)
	assert.Equal(t, []string{"evt_123"}, receivedIDs)
}

// Test: RegisteredEventTypes returns empty list
func TestEventHandler_RegisteredEventTypesEmpty(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	types := handler.RegisteredEventTypes()
	assert.Empty(t, types)
}

// Test: RegisteredEventTypes returns single event type
func TestEventHandler_RegisteredEventTypesSingle(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		return nil
	}

	err := handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	types := handler.RegisteredEventTypes()
	assert.Equal(t, []string{"v1.billing.meter.error_report_triggered"}, types)
}

// Test: RegisteredEventTypes returns multiple event types in alphabetical order
func TestEventHandler_RegisteredEventTypesMultipleAlphabetized(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	callback := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	callback1 := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		return nil
	}
	callback2 := func(ctx context.Context, event *V1BillingMeterNoMeterFoundEventNotification, client *Client) error {
		return nil
	}
	callback3 := func(ctx context.Context, event *V2CoreAccountCreatedEventNotification, client *Client) error {
		return nil
	}

	// Register in non-alphabetical order
	err := callback.OnV2CoreAccountCreated(callback3)
	assert.NoError(t, err)
	err = callback.OnV1BillingMeterErrorReportTriggered(callback1)
	assert.NoError(t, err)
	err = callback.OnV1BillingMeterNoMeterFound(callback2)
	assert.NoError(t, err)

	types := callback.RegisteredEventTypes()
	expected := []string{
		"v1.billing.meter.error_report_triggered",
		"v1.billing.meter.no_meter_found",
		"v2.core.account.created",
	}

	assert.Equal(t, expected, types)
}

// Test: WithoutVerification routes event to registered handler
func TestWithoutVerification_RoutesEventToHandler(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	var unhandledCalled bool
	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		unhandledCalled = true
		return nil
	}

	handler := NewEventNotificationHandlerWithoutVerification(client, onUnhandled)

	var handlerCalled bool
	var receivedEvent *V1BillingMeterErrorReportTriggeredEventNotification
	var receivedClient *Client

	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		handlerCalled = true
		receivedEvent = event
		receivedClient = client
		return nil
	}

	err := handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	// Execute — no signature header required
	payload := v1BillingMeterPayload()
	err = handler.Handle(context.TODO(), []byte(payload))

	// Assert
	assert.NoError(t, err)
	assert.True(t, handlerCalled, "Handler should have been called")
	assert.NotNil(t, receivedEvent, "Handler should have received event")
	assert.Equal(t, "v1.billing.meter.error_report_triggered", receivedEvent.Type)
	assert.Equal(t, "evt_123", receivedEvent.ID)
	assert.Equal(t, "mtr_123", receivedEvent.RelatedObject.ID)
	assert.NotNil(t, receivedClient, "Handler should have received client")
	assert.False(t, unhandledCalled, "Unhandled handler should not be called")
}

// Test: WithoutVerification routes known unregistered event to fallback
func TestWithoutVerification_FallbackForUnregisteredEvent(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	var unhandledCalled bool
	var unhandledEvent EventNotificationContainer
	var unhandledDetails UnhandledNotificationDetails

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		unhandledCalled = true
		unhandledEvent = notif
		unhandledDetails = details
		return nil
	}

	handler := NewEventNotificationHandlerWithoutVerification(client, onUnhandled)

	// Don't register a handler for this known event type
	payload := v1BillingMeterPayload()
	err := handler.Handle(context.TODO(), []byte(payload))

	assert.NoError(t, err)
	assert.True(t, unhandledCalled, "Fallback should have been called")
	assert.NotNil(t, unhandledEvent)

	_, isKnown := unhandledEvent.(*V1BillingMeterErrorReportTriggeredEventNotification)
	assert.True(t, isKnown, "Event should be V1BillingMeterErrorReportTriggeredEventNotification")
	assert.True(t, unhandledDetails.IsKnownEventType, "Known event should have IsKnownEventType=true")
}

// Test: WithoutVerification routes unknown event type to fallback with IsKnownEventType=false
func TestWithoutVerification_UnknownEventType(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	var unhandledCalled bool
	var unhandledEvent EventNotificationContainer
	var unhandledDetails UnhandledNotificationDetails

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		unhandledCalled = true
		unhandledEvent = notif
		unhandledDetails = details
		return nil
	}

	handler := NewEventNotificationHandlerWithoutVerification(client, onUnhandled)

	payload := unknownEventPayload()
	err := handler.Handle(context.TODO(), []byte(payload))

	assert.NoError(t, err)
	assert.True(t, unhandledCalled, "Fallback should have been called")
	assert.NotNil(t, unhandledEvent)

	_, isUnknown := unhandledEvent.(*UnknownEventNotification)
	assert.True(t, isUnknown, "Event should be UnknownEventNotification")
	assert.Equal(t, "llama.created", unhandledEvent.GetEventNotification().Type)
	assert.False(t, unhandledDetails.IsKnownEventType, "Unknown event should have IsKnownEventType=false")
}

// Test: WithoutVerification propagates event stripe_context to the client in callbacks
func TestWithoutVerification_ContextPropagation(t *testing.T) {
	config := &BackendConfig{StripeContext: String("original_context_123")}
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(config)))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandlerWithoutVerification(client, onUnhandled)

	var receivedContext *string

	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		receivedContext = client.backends.config.StripeContext
		return nil
	}

	err := handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	// Verify original context before handle
	assert.Equal(t, "original_context_123", *client.backends.config.StripeContext)

	payload := v1BillingMeterPayload()
	err = handler.Handle(context.TODO(), []byte(payload))

	assert.NoError(t, err)
	assert.NotNil(t, receivedContext)
	assert.Equal(t, "event_context_456", *receivedContext, "Handler should receive event's stripe_context")
	// Original client context should be unchanged
	assert.Equal(t, "original_context_123", *client.backends.config.StripeContext)
}

// Test: WithoutVerification On* methods inherited from embedded handler work correctly
func TestWithoutVerification_InheritedOnMethods(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandlerWithoutVerification(client, onUnhandled)

	var billingCalled bool
	var noMeterCalled bool

	billingCallback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		billingCalled = true
		return nil
	}
	noMeterCallback := func(ctx context.Context, event *V1BillingMeterNoMeterFoundEventNotification, client *Client) error {
		noMeterCalled = true
		return nil
	}

	// Register both handlers via the promoted On* methods
	err := handler.OnV1BillingMeterErrorReportTriggered(billingCallback)
	assert.NoError(t, err)
	err = handler.OnV1BillingMeterNoMeterFound(noMeterCallback)
	assert.NoError(t, err)

	// RegisteredEventTypes is also promoted and should reflect both registrations
	types := handler.RegisteredEventTypes()
	assert.Equal(t, []string{"v1.billing.meter.error_report_triggered", "v1.billing.meter.no_meter_found"}, types)

	// Route billing event — only billing handler should fire
	err = handler.Handle(context.TODO(), []byte(v1BillingMeterPayload()))
	assert.NoError(t, err)
	assert.True(t, billingCalled, "Billing handler should have been called")
	assert.False(t, noMeterCalled, "NoMeter handler should not have been called yet")

	// Route no-meter event — only no-meter handler should fire
	err = handler.Handle(context.TODO(), []byte(v1BillingMeterNoMeterFoundPayload()))
	assert.NoError(t, err)
	assert.True(t, noMeterCalled, "NoMeter handler should have been called")
}

// Test: NewEventNotificationHandler panics when webhookSecret is blank
func TestNewEventNotificationHandler_PanicsOnEmptySecret(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	for name, secret := range map[string]string{
		"empty":           "",
		"space":           " ",
		"tab":             "\t",
		"carriage return": "\r",
		"line feed":       "\n",
		"form feed":       "\f",
		"vertical tab":    "\v",
		"mixed":           " \t\r\n\f\v",
	} {
		t.Run(name, func(t *testing.T) {
			assert.PanicsWithValue(t, "webhookSecret must be a non-empty string", func() {
				NewEventNotificationHandler(client, secret, onUnhandled)
			})
		})
	}
}

func TestPrintingEventNotificationHandlerDoesNotLeakWebhookSecret(t *testing.T) {
	handler := NewEventNotificationHandler(NewClient("sk_test_1234"), testWebhookSecret, nil)
	for _, tc := range []struct {
		name  string
		value any
	}{
		{"value", *handler},
		{"pointer", handler},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q"} {
				assert.NotContains(t, fmt.Sprintf(verb, tc.value), testWebhookSecret, verb)
			}

			var output bytes.Buffer
			log.New(&output, "", 0).Print(tc.value)
			assert.NotContains(t, output.String(), testWebhookSecret, "log")
			output.Reset()

			slog.New(slog.NewTextHandler(&output, nil)).Info("event", "handler", tc.value)
			assert.NotContains(t, output.String(), testWebhookSecret, "slog.TextHandler")
		})
	}
}

func TestNewEventNotificationHandler_NonBlankSecret(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	for name, secret := range map[string]string{
		"surrounded by ASCII whitespace": " \tsecret\r\n",
		"non-breaking space only":        "\u00a0",
	} {
		t.Run(name, func(t *testing.T) {
			handler := NewEventNotificationHandler(client, secret, nil)
			assert.Equal(t, secret, handler.webhookSecret)
		})
	}
}

// Test: With no PreHandle hook registered, the callback still runs (regression)
func TestPreHandle_NoHookRegistered_CallbackStillRuns(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	var callbackCalled bool
	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		callbackCalled = true
		return nil
	}

	err := handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err = handler.Handle(context.TODO(), []byte(payload), sigHeader)

	assert.NoError(t, err)
	assert.True(t, callbackCalled, "Callback should have been called")
}

// Test: PreHandle hook returning (true, nil) allows the callback to run, and runs first
func TestPreHandle_ReturnsTrue_CallbackRunsAfterHook(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	var order []string

	err := handler.PreHandle(func(ctx context.Context, notif EventNotificationContainer, client *Client) (bool, error) {
		order = append(order, "preHandle")
		return true, nil
	})
	assert.NoError(t, err)

	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		order = append(order, "callback")
		return nil
	}

	err = handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err = handler.Handle(context.TODO(), []byte(payload), sigHeader)

	assert.NoError(t, err)
	assert.Equal(t, []string{"preHandle", "callback"}, order, "PreHandle should run before the callback")
}

// Test: PreHandle hook returning (false, nil) prevents the registered callback from running
func TestPreHandle_ReturnsFalse_RegisteredCallbackDoesNotRun(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	err := handler.PreHandle(func(ctx context.Context, notif EventNotificationContainer, client *Client) (bool, error) {
		return false, nil
	})
	assert.NoError(t, err)

	var callbackCalled bool
	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		callbackCalled = true
		return nil
	}

	err = handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err = handler.Handle(context.TODO(), []byte(payload), sigHeader)

	assert.NoError(t, err)
	assert.False(t, callbackCalled, "Registered callback should not have been called")
}

// Test: PreHandle hook returning (false, nil) for an unknown event type prevents the fallback from running
func TestPreHandle_ReturnsFalse_FallbackDoesNotRunForUnknownEvent(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	var unhandledCalled bool
	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		unhandledCalled = true
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	err := handler.PreHandle(func(ctx context.Context, notif EventNotificationContainer, client *Client) (bool, error) {
		return false, nil
	})
	assert.NoError(t, err)

	payload := unknownEventPayload()
	sigHeader := generateTestSignature(payload)
	err = handler.Handle(context.TODO(), []byte(payload), sigHeader)

	assert.NoError(t, err)
	assert.False(t, unhandledCalled, "Fallback should not have been called")
}

// Test: PreHandle hook receives the context-scoped client, and the handler's own client is unmutated
func TestPreHandle_ReceivesContextScopedClient(t *testing.T) {
	config := &BackendConfig{StripeContext: String("original_context_123")}
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(config)))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	var receivedContext *string
	err := handler.PreHandle(func(ctx context.Context, notif EventNotificationContainer, hookClient *Client) (bool, error) {
		receivedContext = hookClient.backends.config.StripeContext
		return true, nil
	})
	assert.NoError(t, err)

	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		return nil
	}
	err = handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	// Verify original context before handle
	assert.Equal(t, "original_context_123", *client.backends.config.StripeContext)

	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err = handler.Handle(context.TODO(), []byte(payload), sigHeader)
	assert.NoError(t, err)

	assert.NotNil(t, receivedContext)
	assert.Equal(t, "event_context_456", *receivedContext, "PreHandle should receive event's stripe_context")

	// Handler's own client should be unmutated
	assert.Equal(t, "original_context_123", *client.backends.config.StripeContext)
}

// Test: PreHandle hook returning a non-nil error aborts handling; the error is returned from
// Handle and no callback runs
func TestPreHandle_ReturnsError_AbortsHandling(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	var unhandledCalled bool
	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		unhandledCalled = true
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	preHandleErr := fmt.Errorf("pre-handle failure")
	err := handler.PreHandle(func(ctx context.Context, notif EventNotificationContainer, client *Client) (bool, error) {
		return false, preHandleErr
	})
	assert.NoError(t, err)

	var callbackCalled bool
	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		callbackCalled = true
		return nil
	}
	err = handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err = handler.Handle(context.TODO(), []byte(payload), sigHeader)

	assert.Error(t, err)
	assert.Equal(t, preHandleErr, err)
	assert.False(t, callbackCalled, "Callback should not have been called")
	assert.False(t, unhandledCalled, "Fallback should not have been called")
}

// Test: PreHandle cannot be registered after handling
func TestPreHandle_CannotRegisterAfterHandling(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	payload := v1BillingMeterPayload()
	sigHeader := generateTestSignature(payload)
	err := handler.Handle(context.TODO(), []byte(payload), sigHeader)
	assert.NoError(t, err)

	err = handler.PreHandle(func(ctx context.Context, notif EventNotificationContainer, client *Client) (bool, error) {
		return true, nil
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot register new callbacks after an event has been handled")
}

// Test: PreHandle cannot be registered twice
func TestPreHandle_CannotRegisterTwice(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)

	hook := func(ctx context.Context, notif EventNotificationContainer, client *Client) (bool, error) {
		return true, nil
	}

	err := handler.PreHandle(hook)
	assert.NoError(t, err)

	err = handler.PreHandle(hook)
	assert.Error(t, err)
}

// Test: PreHandle is promoted onto EventNotificationHandlerWithoutVerification and gates it too
func TestWithoutVerification_PreHandleIsPromotedAndGatesHandling(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	var unhandledCalled bool
	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		unhandledCalled = true
		return nil
	}

	handler := NewEventNotificationHandlerWithoutVerification(client, onUnhandled)

	var preHandleCalled bool
	err := handler.PreHandle(func(ctx context.Context, notif EventNotificationContainer, client *Client) (bool, error) {
		preHandleCalled = true
		return false, nil
	})
	assert.NoError(t, err)

	var callbackCalled bool
	callback := func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
		callbackCalled = true
		return nil
	}
	err = handler.OnV1BillingMeterErrorReportTriggered(callback)
	assert.NoError(t, err)

	payload := v1BillingMeterPayload()
	err = handler.Handle(context.TODO(), []byte(payload))

	assert.NoError(t, err)
	assert.True(t, preHandleCalled, "PreHandle hook should have been called")
	assert.False(t, callbackCalled, "Registered callback should not have been called")
	assert.False(t, unhandledCalled, "Fallback should not have been called")
}

// Test: PreHandle registration errors (already-registered, and post-handling) are surfaced
// through the promoted method on EventNotificationHandlerWithoutVerification
func TestWithoutVerification_PreHandleRegistrationErrorsArePromoted(t *testing.T) {
	client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{})))

	onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
		return nil
	}

	handler := NewEventNotificationHandlerWithoutVerification(client, onUnhandled)

	hook := func(ctx context.Context, notif EventNotificationContainer, client *Client) (bool, error) {
		return true, nil
	}

	err := handler.PreHandle(hook)
	assert.NoError(t, err)

	// Duplicate registration fails via the promoted method
	err = handler.PreHandle(hook)
	assert.Error(t, err)

	payload := v1BillingMeterPayload()
	err = handler.Handle(context.TODO(), []byte(payload))
	assert.NoError(t, err)

	// Registration after handling fails via the promoted method
	err = handler.PreHandle(hook)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot register new callbacks after an event has been handled")
}

// Test: V2CoreEventRelatedSingletonObject holds only the type and url. It's the related
// object type for events whose related object has no standalone id.
func TestV2CoreEventRelatedSingletonObject(t *testing.T) {
	t.Run("unmarshals type and url", func(t *testing.T) {
		var related V2CoreEventRelatedSingletonObject
		err := json.Unmarshal([]byte(`{
			"type": "balance",
			"url": "/v1/balance"
		}`), &related)

		assert.NoError(t, err)
		assert.Equal(t, "balance", related.Type)
		assert.Equal(t, "/v1/balance", related.URL)
	})

	t.Run("has no ID field", func(t *testing.T) {
		singletonType := reflect.TypeOf(V2CoreEventRelatedSingletonObject{})

		_, hasID := singletonType.FieldByName("ID")
		assert.False(t, hasID, "Singleton related objects have no standalone id")
		assert.Equal(t, 2, singletonType.NumField(), "Only Type and URL should be present")

		// ...unlike the type shared by every other event
		_, sharedHasID := reflect.TypeOf(V2CoreEventRelatedObject{}).FieldByName("ID")
		assert.True(t, sharedHasID)
	})

	t.Run("ignores an id in the payload", func(t *testing.T) {
		var related V2CoreEventRelatedSingletonObject
		err := json.Unmarshal([]byte(`{
			"id": null,
			"type": "balance",
			"url": "/v1/balance"
		}`), &related)

		assert.NoError(t, err)
		assert.Equal(t, "balance", related.Type)
		assert.Equal(t, "/v1/balance", related.URL)
	})
}
