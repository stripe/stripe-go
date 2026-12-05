package stripe_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	assert "github.com/stretchr/testify/require"
	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/customer"
	"github.com/stripe/stripe-go/v87/oauth"
	"github.com/stripe/stripe-go/v87/rawrequest"
	. "github.com/stripe/stripe-go/v87/testing"
)

func TestNewClient(t *testing.T) {
	client := stripe.NewClient("foo")
	assert.NotNil(t, client)
}

func TestNewClientWithNilBackend(t *testing.T) {
	client := stripe.NewClient("foo", nil)
	assert.NotNil(t, client)
}

func TestDecodeV2EventNotificationContextVariants(t *testing.T) {
	type testCase struct {
		name               string
		input              string
		contextShouldBeNil bool
		expectedStr        string
	}

	tests := []testCase{
		{
			name:               "Null context",
			input:              `{"context":null}`,
			contextShouldBeNil: true,
			expectedStr:        "",
		},
		{
			name:               "Missing context",
			input:              `{}`,
			contextShouldBeNil: true,
			expectedStr:        "",
		},
		{
			name:               "Single word context",
			input:              `{"context":"acct_123"}`,
			contextShouldBeNil: false,
			expectedStr:        "acct_123",
		},
		{
			name:               "Delimited context",
			input:              `{"context":"a/b/c"}`,
			contextShouldBeNil: false,
			expectedStr:        "a/b/c",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var notif stripe.V2CoreEventNotification
			err := json.Unmarshal([]byte(tc.input), &notif)
			assert.NoError(t, err)

			if tc.contextShouldBeNil {
				assert.Nil(t, notif.Context)
			} else {
				assert.NotNil(t, notif.Context)
				assert.Equal(t, tc.expectedStr, *notif.Context.StringPtr())
			}
		})
	}
}

func TestParseEventNotification(t *testing.T) {
	eventNotification := &stripe.V1BillingMeterErrorReportTriggeredEventNotification{
		V2CoreEventNotification: stripe.V2CoreEventNotification{
			ID:       "evt_123",
			Object:   "v2.core.event",
			Type:     "v1.billing.meter.error_report_triggered",
			Livemode: true,
			Created:  time.Now(),
			Context:  nil,
		},
		RelatedObject: stripe.V2CoreEventRelatedObject{
			ID:   "bm_123",
			Type: "billing.meter",
			URL:  "/v1/billing/meters/bm_123",
		},
	}
	eventNotificationJSON, err := json.Marshal(eventNotification)
	assert.NoError(t, err)

	p := stripe.SignedPayload{
		UnsignedPayload: stripe.UnsignedPayload{
			Payload:   eventNotificationJSON,
			Timestamp: time.Now(),
			Secret:    "whsec_test_secret",
			Scheme:    "v1",
		},
	}
	p.Signature = stripe.ComputeSignature(p.Timestamp, p.Payload, p.Secret)
	p.Header = generateHeader(p)
	sc := stripe.NewClient("sk_test_secret")
	eventNotificationContainer, err := sc.ParseEventNotification(p.Payload, p.Header, p.Secret)
	assert.NoError(t, err)

	// Type assert the container itself, not the result of GetEventNotification()
	specificEventNotification, ok := eventNotificationContainer.(*stripe.V1BillingMeterErrorReportTriggeredEventNotification)
	assert.True(t, ok)

	assert.Equal(t, "evt_123", specificEventNotification.ID)
	assert.Equal(t, "v2.core.event", specificEventNotification.Object)
	assert.Equal(t, "v1.billing.meter.error_report_triggered", specificEventNotification.Type)
	assert.Equal(t, true, specificEventNotification.Livemode)
	assert.Equal(t, "bm_123", specificEventNotification.RelatedObject.ID)
	assert.Equal(t, "billing.meter", specificEventNotification.RelatedObject.Type)
	assert.Equal(t, "/v1/billing/meters/bm_123", specificEventNotification.RelatedObject.URL)
}

func TestParseEventNotification_ErrorOnV1Event(t *testing.T) {
	v1Payload := []byte(`{"id": "evt_123", "object": "event", "type": "charge.succeeded"}`)

	p := stripe.SignedPayload{
		UnsignedPayload: stripe.UnsignedPayload{
			Payload:   v1Payload,
			Timestamp: time.Now(),
			Secret:    "whsec_test_secret",
			Scheme:    "v1",
		},
	}
	p.Signature = stripe.ComputeSignature(p.Timestamp, p.Payload, p.Secret)
	p.Header = generateHeader(p)

	sc := stripe.NewClient("sk_test_secret")
	_, err := sc.ParseEventNotification(p.Payload, p.Header, p.Secret)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "ConstructEvent")
}

func TestParseEventNotificationNoTolerance(t *testing.T) {
	unknownEvent := &stripe.UnknownEventNotification{
		V2CoreEventNotification: stripe.V2CoreEventNotification{
			ID:       "evt_123",
			Object:   "v2.core.event",
			Type:     "charge.succeeded",
			Livemode: true,
			Created:  time.Now(),
			Context:  nil,
		},
		RelatedObject: &stripe.V2CoreEventRelatedObject{
			ID:   "ch_123",
			Type: "charge",
			URL:  "/v1/charges/ch_123",
		},
	}
	eventJSON, err := json.Marshal(unknownEvent)
	assert.NoError(t, err)
	p := stripe.SignedPayload{
		UnsignedPayload: stripe.UnsignedPayload{
			Payload:   eventJSON,
			Timestamp: time.Now(),
			Secret:    "whsec_test_secret",
			Scheme:    "v1",
		},
	}
	p.Signature = stripe.ComputeSignature(p.Timestamp, p.Payload, p.Secret)
	p.Header = generateHeader(p)
	sc := stripe.NewClient("sk_test_secret")
	_, err = sc.ParseEventNotification(p.Payload, p.Header, p.Secret, stripe.WithTolerance(0))
	assert.Equal(t, stripe.ErrWebhookTooOld, err)
}

func generateHeader(p stripe.SignedPayload) string {
	return fmt.Sprintf("t=%d,%s=%s", p.Timestamp.Unix(), p.Scheme, hex.EncodeToString(p.Signature))
}

func TestParseEventNotificationPing(t *testing.T) {
	// Simulate a meter error event notification
	payload := []byte(`{
		"id": "evt_test_webhook",
		"type": "v2.core.event_destination.ping"
		}`)

	evt, err := stripe.EventNotificationFromJSON(payload, *stripe.NewClient("sk_test_secret"))
	if err != nil {
		t.Errorf("Failed to parse event notification: %v", err)
	}
	assert.IsType(t, &stripe.V2CoreEventDestinationPingEventNotification{}, evt)
}

func TestParseUnknownEventNotification(t *testing.T) {
	payload := []byte(`{
		"id": "evt_test_webhook",
		"type": "imaginary"
		}`)

	evt, err := stripe.EventNotificationFromJSON(payload, *stripe.NewClient("sk_test_secret"))
	if err != nil {
		t.Errorf("Failed to parse event notification: %v", err)
	}
	notif := evt.(*stripe.UnknownEventNotification)
	assert.IsType(t, &stripe.UnknownEventNotification{}, evt)

	// just returns nill
	_, err = notif.FetchRelatedObject(context.TODO())
	assert.Nil(t, err)
}

// Integrations commonly log webhook payloads with fmt or slog, so neither may
// print the API key held by the client.
func formatsWithoutKey(t *testing.T, v interface{}, key string) {
	t.Helper()
	// %p skips Format entirely, so it exercises the key's pointer indirection.
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%p"} {
		assert.NotContains(t, fmt.Sprintf(verb, v), key, verb)
	}
	var buf bytes.Buffer
	slog.New(slog.NewTextHandler(&buf, nil)).Info("event", "value", v)
	assert.NotContains(t, buf.String(), key, "slog.TextHandler")
}

type jsonServiceBackend struct {
	stripe.Backend `json:"-"`
	Label          string
	requestKey     string
}

func (b *jsonServiceBackend) Call(_, _, key string, _ stripe.ParamsContainer, _ stripe.LastResponseSetter) error {
	b.requestKey = key
	return nil
}

func (b *jsonServiceBackend) RawRequest(_, _, key, _ string, _ *stripe.RawParams) (*stripe.APIResponse, error) {
	b.requestKey = key
	return nil, nil
}

func TestServiceClientOutputDoesNotLeakAPIKey(t *testing.T) {
	const key = "sk_test_do_not_serialize"
	backend := &jsonServiceBackend{Label: "custom backend"}
	client := stripe.NewClient(key, stripe.WithBackends(&stripe.Backends{API: backend, Connect: backend}))
	legacy := customer.NewClient(key, backend)
	legacyOAuth := oauth.NewClient(key, backend)
	rawClient := rawrequest.NewClient(key, backend)

	for _, v := range []struct {
		name  string
		value any
	}{
		{"service pointer", client.V1Customers},
		{"service value", *client.V1Customers},
		{"legacy client pointer", legacy},
		{"legacy client value", *legacy},
		{"OAuth service", client.OAuth},
		{"OAuth service value", *client.OAuth},
		{"legacy OAuth client", *legacyOAuth},
		{"raw request client", *rawClient},
		{"parent client", client},
	} {
		t.Run(v.name, func(t *testing.T) {
			formatsWithoutKey(t, v.value, key)

			data, err := json.Marshal(v.value)
			assert.NoError(t, err)
			assert.Contains(t, string(data), backend.Label)
			assert.NotContains(t, string(data), key)
			assert.NotContains(t, string(data), `"Key":`)
		})
	}

	_, err := client.V1Customers.Retrieve(context.Background(), "cus_test", nil)
	assert.NoError(t, err)
	assert.Equal(t, key, backend.requestKey)

	backend.requestKey = ""
	_, err = legacy.Get("cus_test", nil) //nolint:staticcheck // Exercise the deprecated client for backward compatibility.
	assert.NoError(t, err)
	assert.Equal(t, key, backend.requestKey)

	backend.requestKey = ""
	params := &stripe.OAuthTokenParams{}
	_, err = client.OAuth.Create(context.Background(), params)
	assert.NoError(t, err)
	assert.Equal(t, key, backend.requestKey)
	assert.Equal(t, key, stripe.StringValue(params.ClientSecret))

	*params.ClientSecret = "sk_test_other"
	backend.requestKey = ""
	_, err = client.OAuth.Delete(context.Background(), nil)
	assert.NoError(t, err)
	assert.Equal(t, key, backend.requestKey)

	backend.requestKey = ""
	_, err = legacyOAuth.Del(&stripe.DeauthorizeParams{})
	assert.NoError(t, err)
	assert.Equal(t, key, backend.requestKey)

	backend.requestKey = ""
	_, err = rawClient.RawRequest(http.MethodGet, "/v1/customers", "", nil)
	assert.NoError(t, err)
	assert.Equal(t, key, backend.requestKey)
}

func TestServiceClientKeyOverride(t *testing.T) {
	const constructorKey = "sk_test_constructor"
	const overrideKey = "sk_test_override"
	backend := &jsonServiceBackend{Label: "custom backend"}
	client := stripe.NewClient(constructorKey, stripe.WithBackends(&stripe.Backends{API: backend, Connect: backend}))
	legacy := customer.Client{B: backend, Key: overrideKey} //nolint:staticcheck // Verify existing literals still work.
	raw := rawrequest.NewClient(constructorKey, backend)
	serviceKey := &client.V1Customers.Key //nolint:staticcheck // Verify the deprecated override remains usable.
	oauthKey := &client.OAuth.Key         //nolint:staticcheck // Verify the deprecated override remains usable.
	rawKey := &raw.Key                    //nolint:staticcheck // Verify the deprecated override remains usable.

	assert.Empty(t, *serviceKey)
	assert.Empty(t, *oauthKey)
	assert.Empty(t, *rawKey)

	*serviceKey = overrideKey
	_, err := client.V1Customers.Retrieve(context.Background(), "cus_test", nil)
	assert.NoError(t, err)
	assert.Equal(t, overrideKey, backend.requestKey)

	*serviceKey = ""
	_, err = client.V1Customers.Retrieve(context.Background(), "cus_test", nil)
	assert.NoError(t, err)
	assert.Equal(t, constructorKey, backend.requestKey)

	backend.requestKey = ""
	_, err = legacy.Get("cus_test", nil) //nolint:staticcheck // Verify the legacy client still sends the literal's key.
	assert.NoError(t, err)
	assert.Equal(t, overrideKey, backend.requestKey)

	backend.requestKey = ""
	*oauthKey = overrideKey
	params := &stripe.OAuthTokenParams{}
	_, err = client.OAuth.Create(context.Background(), params)
	assert.NoError(t, err)
	assert.Equal(t, overrideKey, backend.requestKey)
	assert.Equal(t, overrideKey, stripe.StringValue(params.ClientSecret))

	backend.requestKey = ""
	*rawKey = overrideKey
	_, err = raw.RawRequest(http.MethodGet, "/v1/customers", "", nil)
	assert.NoError(t, err)
	assert.Equal(t, overrideKey, backend.requestKey)

	for _, service := range []any{legacy, raw, client.OAuth} {
		data, err := json.Marshal(service)
		assert.NoError(t, err)
		assert.Contains(t, string(data), backend.Label)
		assert.NotContains(t, string(data), overrideKey)
	}
}

func TestPrintingEventNotificationDoesNotLeakAPIKey(t *testing.T) {
	key := "sk_test_do_not_print"
	client := stripe.NewClient(key)
	tests := []struct {
		name    string
		payload string
		// printed output must still include this, so redaction doesn't drop fields
		wantInOutput string
	}{
		{
			name:         "with related object",
			payload:      `{"id": "evt_123", "object": "v2.core.event", "type": "v1.billing.meter.error_report_triggered", "related_object": {"id": "mtr_123", "type": "billing.meter", "url": "/v1/billing/meters/mtr_123"}}`,
			wantInOutput: "RelatedObject:{ID:mtr_123",
		},
		{
			name:         "with singleton related object",
			payload:      `{"id": "evt_234", "object": "v2.core.event", "type": "v1.balance.available", "related_object": {"type": "balance", "url": "/v1/balance"}}`,
			wantInOutput: "RelatedObject:{Type:balance URL:/v1/balance}",
		},
		{
			name:         "without related object",
			payload:      `{"id": "evt_345", "object": "v2.core.event", "type": "v1.account.application.authorized"}`,
			wantInOutput: "ID:evt_345",
		},
		{
			name:         "unknown event type",
			payload:      `{"id": "evt_456", "object": "v2.core.event", "type": "imaginary", "related_object": {"id": "llama_123", "type": "llama", "url": "/v1/llamas/llama_123"}}`,
			wantInOutput: "RelatedObject:0x",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notif, err := client.ParseEventNotificationWithoutVerification([]byte(tt.payload))
			assert.NoError(t, err)

			formatsWithoutKey(t, notif, key)
			formatsWithoutKey(t, reflect.ValueOf(notif).Elem().Interface(), key)
			formatsWithoutKey(t, notif.GetEventNotification(), key)
			formatsWithoutKey(t, *notif.GetEventNotification(), key)
			assert.Contains(t, fmt.Sprintf("%+v", notif), tt.wantInOutput)
		})
	}
}

func TestPrintingClientDoesNotLeakAPIKey(t *testing.T) {
	key := "sk_test_do_not_print"
	client := stripe.NewClient(key)
	formatsWithoutKey(t, client, key)
	formatsWithoutKey(t, *client, key)
	assert.Equal(t, "stripe.Client{...}", fmt.Sprintf("%+v", client))
	assert.Equal(t, "stripe.Client{...}", fmt.Sprintf("%+v", *client))
}

func TestParseUnknownEventNotificationWithRelatedObject(t *testing.T) {
	relatedObjectResp := `{
		"id": "obj_123",
		"object": "some.imaginary.obj",
		"cool": true
	}`

	// Create mock server that expects a GET to /v1/related_objects/ro_123
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1/related_objects/ro_123", r.URL.Path)
		assert.Equal(t, "Bearer "+TestAPIKey, r.Header.Get("Authorization"))
		assert.Equal(t, "ctx_123", r.Header.Get("Stripe-Context"))
		assert.Equal(t, "event=evt_test_webhook", r.Header.Get("Stripe-Request-Trigger"))
		_, err := w.Write([]byte(relatedObjectResp))
		assert.NoError(t, err)
	}))
	defer server.Close()

	// Create client with custom backend pointing to mock server
	backend := stripe.GetBackendWithConfig(stripe.APIBackend, &stripe.BackendConfig{
		URL: stripe.String(server.URL),
	})
	client := stripe.NewClient(TestAPIKey, stripe.WithBackends(&stripe.Backends{
		API:         backend,
		Connect:     backend,
		Uploads:     backend,
		MeterEvents: backend,
	}))

	payload := []byte(`{
		"id": "evt_test_webhook",
		"type": "imaginary",
		"context": "ctx_123",
		"related_object": {
			"id": "ro_123",
			"type": "related_object",
			"url": "/v1/related_objects/ro_123"
		}}`)

	evt, err := stripe.EventNotificationFromJSON(payload, *client)
	if err != nil {
		t.Errorf("Failed to parse event notification: %v", err)
	}
	notif := evt.(*stripe.UnknownEventNotification)
	assert.IsType(t, &stripe.UnknownEventNotification{}, evt)
	assert.NotNil(t, notif.RelatedObject)

	resp, err := notif.FetchRelatedObject(context.TODO())
	assert.Nil(t, err)
	assert.NotNil(t, resp)

	type randomObj struct {
		Cool bool `json:"cool"`
	}

	var obj randomObj
	err = json.Unmarshal(resp.LastResponse.RawJSON, &obj)
	assert.NoError(t, err)
	assert.True(t, obj.Cool)
}

func TestFetchEventHTTPCall(t *testing.T) {
	// Create mock response for the V2 event retrieve call

	mockEventResponse := `{
		"id": "evt_123",
		"object": "event",
		"type": "v1.billing.meter.error_report_triggered",
		"data": {
			"developer_message_summary": "very cool"
		},
		"related_object": {
			"id": "bm_123",
			"type": "billing.meter",
			"url": "/v1/billing/meters/bm_123"
		}
	}`

	// Create mock server that expects a GET to /v2/core/events/evt_123
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v2/core/events/evt_123", r.URL.Path)
		assert.Equal(t, "Bearer "+TestAPIKey, r.Header.Get("Authorization"))
		assert.Equal(t, "ctx_123", r.Header.Get("Stripe-Context"))
		assert.Equal(t, "event=evt_123", r.Header.Get("Stripe-Request-Trigger"))
		_, err := w.Write([]byte(mockEventResponse))
		assert.NoError(t, err)
	}))
	defer server.Close()

	// Create client with custom backend pointing to mock server
	backend := stripe.GetBackendWithConfig(stripe.APIBackend, &stripe.BackendConfig{
		URL: stripe.String(server.URL),
	})
	client := stripe.NewClient(TestAPIKey, stripe.WithBackends(&stripe.Backends{
		API:         backend,
		Connect:     backend,
		Uploads:     backend,
		MeterEvents: backend,
	}))

	// Create a simple event payload for an unknown event type
	payload := []byte(`{
		"id": "evt_123",
		"object": "v2.core.event",
		"type": "v1.billing.meter.error_report_triggered",
		"context": "ctx_123"
	}`)

	// Create signed payload for ParseEventNotification
	p := stripe.SignedPayload{
		UnsignedPayload: stripe.UnsignedPayload{
			Payload:   payload,
			Timestamp: time.Now(),
			Secret:    "whsec_test_secret",
			Scheme:    "v1",
		},
	}
	p.Signature = stripe.ComputeSignature(p.Timestamp, p.Payload, p.Secret)
	p.Header = generateHeader(p)

	// Parse the event notification - this will set up the client properly
	eventNotificationContainer, err := client.ParseEventNotification(p.Payload, p.Header, p.Secret)
	assert.NoError(t, err)

	eventNotification, ok := eventNotificationContainer.(*stripe.V1BillingMeterErrorReportTriggeredEventNotification)
	assert.True(t, ok)
	assert.NotNil(t, eventNotification)

	event, err := eventNotification.FetchEvent(context.TODO())
	assert.NoError(t, err)

	assert.IsType(t, &stripe.V1BillingMeterErrorReportTriggeredEvent{}, event)
}
func TestFetchRelatedObject(t *testing.T) {
	// Create mock response for the V2 event retrieve call

	mockRelatedObjectResponse := `{
		"id": "bm_123",
		"object": "billing.meter",
		"display_name": "my_cool_meter"
	}`

	// Create mock server that expects a GET to /v1/billing/meters/bm_123
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1/billing/meters/bm_123", r.URL.Path)
		assert.Equal(t, "Bearer "+TestAPIKey, r.Header.Get("Authorization"))
		assert.Equal(t, "event=evt_123", r.Header.Get("Stripe-Request-Trigger"))
		_, err := w.Write([]byte(mockRelatedObjectResponse))
		assert.NoError(t, err)
	}))
	defer server.Close()

	// Create client with custom backend pointing to mock server
	backend := stripe.GetBackendWithConfig(stripe.APIBackend, &stripe.BackendConfig{
		URL: stripe.String(server.URL),
	})
	client := stripe.NewClient(TestAPIKey, stripe.WithBackends(&stripe.Backends{
		API:         backend,
		Connect:     backend,
		Uploads:     backend,
		MeterEvents: backend,
	}))

	// Create a simple event payload for an unknown event type
	payload := []byte(`{
		"id": "evt_123",
		"object": "v2.core.event",
		"type": "v1.billing.meter.error_report_triggered",
		"related_object": {
			"id": "bm_123",
			"type": "billing.meter",
			"url": "/v1/billing/meters/bm_123"
		}
	}`)

	// Create signed payload for ParseEventNotification
	p := stripe.SignedPayload{
		UnsignedPayload: stripe.UnsignedPayload{
			Payload:   payload,
			Timestamp: time.Now(),
			Secret:    "whsec_test_secret",
			Scheme:    "v1",
		},
	}
	p.Signature = stripe.ComputeSignature(p.Timestamp, p.Payload, p.Secret)
	p.Header = generateHeader(p)

	// Parse the event notification - this will set up the client properly
	eventNotificationContainer, err := client.ParseEventNotification(p.Payload, p.Header, p.Secret)
	assert.NoError(t, err)

	eventNotification, ok := eventNotificationContainer.(*stripe.V1BillingMeterErrorReportTriggeredEventNotification)
	assert.Nil(t, eventNotification.Context)
	assert.True(t, ok)
	assert.NotNil(t, eventNotification)
	assert.NotNil(t, eventNotification.RelatedObject)

	event, err := eventNotification.FetchRelatedObject(context.TODO())
	assert.NoError(t, err)

	assert.IsType(t, &stripe.BillingMeter{}, event)
	assert.Equal(t, "", event.LastResponse.Header.Get("Stripe-Context"))
}

func TestV2ListKeepsRequestHeadersAcrossPages(t *testing.T) {
	for _, tc := range []struct {
		name         string
		context      *string
		headers      http.Header
		key          *string
		wantContext  string
		wantFirstKey string
	}{
		{
			name:         "request scope and explicit idempotency key",
			context:      stripe.String("acct_request"),
			key:          stripe.String("explicit-key"),
			wantContext:  "acct_request",
			wantFirstKey: "explicit-key",
		},
		{name: "backend scope", wantContext: "acct_default"},
		{name: "explicitly empty scope", context: stripe.String(""), wantContext: ""},
		{
			name:         "header override and raw idempotency key",
			context:      stripe.String("acct_request"),
			headers:      http.Header{"Stripe-Context": {"acct_override"}, "X-Custom": {"value"}, "idempotency-key": {"raw-key"}},
			wantContext:  "acct_override",
			wantFirstKey: "raw-key",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const firstURI = "/v2/core/accounts?limit=1"
			const nextURI = "/v2/core/accounts?page=second"
			requests := make(chan *http.Request, 2)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				select {
				case requests <- r:
				default:
					http.Error(w, "unexpected request", http.StatusBadRequest)
					return
				}
				var err error
				switch r.RequestURI {
				case firstURI:
					_, err = fmt.Fprintf(w, `{"data":[{"id":"acct_first"}],"next_page_url":%q}`, nextURI)
				case nextURI:
					_, err = fmt.Fprint(w, `{"data":[{"id":"acct_second"}]}`)
				default:
					http.Error(w, "unexpected request", http.StatusBadRequest)
				}
				if err != nil {
					t.Errorf("write response for %s: %v", r.RequestURI, err)
				}
			}))
			defer server.Close()

			backend := stripe.GetBackendWithConfig(stripe.APIBackend, &stripe.BackendConfig{
				URL:               stripe.String(server.URL),
				StripeContext:     stripe.String("acct_default"),
				MaxNetworkRetries: stripe.Int64(0),
			})
			client := stripe.NewClient(TestAPIKey, stripe.WithBackends(&stripe.Backends{API: backend}))
			params := &stripe.V2CoreAccountListParams{
				Params: stripe.Params{
					StripeAccount:  stripe.String("acct_connected"),
					StripeContext:  tc.context,
					Headers:        tc.headers,
					IdempotencyKey: tc.key,
				},
				Limit: stripe.Int64(1),
			}
			pages := client.V2CoreAccounts.List(context.Background(), params)

			*params.StripeAccount = "acct_changed"
			if params.StripeContext != nil {
				*params.StripeContext = "acct_changed"
			}
			if params.Headers != nil {
				params.Headers.Set("Stripe-Context", "acct_changed")
			}

			var ids []string
			for account, err := range pages.All(context.Background()) {
				assert.NoError(t, err)
				ids = append(ids, account.ID)
			}
			assert.Equal(t, []string{"acct_first", "acct_second"}, ids)
			assert.Len(t, requests, 2)
			for _, uri := range []string{firstURI, nextURI} {
				req := <-requests
				assert.Equal(t, uri, req.RequestURI)
				assert.Equal(t, http.MethodGet, req.Method)
				if uri == firstURI {
					assert.Equal(t, tc.wantFirstKey, req.Header.Get("Idempotency-Key"))
				} else {
					assert.Empty(t, req.Header.Values("Idempotency-Key"))
				}
				assert.Equal(t, "acct_connected", req.Header.Get("Stripe-Account"))
				assert.Equal(t, []string{tc.wantContext}, req.Header.Values("Stripe-Context"))
				if tc.headers != nil {
					assert.Equal(t, "value", req.Header.Get("X-Custom"))
				}
			}
		})
	}
}

func TestFetchedEventRelatedObjectUsesEventContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "acct_child", r.Header.Get("Stripe-Context"))
		switch r.URL.Path {
		case "/v2/core/events/evt_123":
			_, err := w.Write([]byte(`{
				"id": "evt_123",
				"object": "v2.core.event",
				"type": "v1.product.updated",
				"context": "acct_child",
				"related_object": {
					"id": "prod_shared",
					"type": "product",
					"url": "/v1/products/prod_shared"
				}
			}`))
			assert.NoError(t, err)
		case "/v1/products/prod_shared":
			assert.Equal(t, "event=evt_123", r.Header.Get("Stripe-Request-Trigger"))
			_, err := w.Write([]byte(`{"id":"prod_shared","object":"product"}`))
			assert.NoError(t, err)
		default:
			t.Fatalf("unexpected request path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	backend := stripe.GetBackendWithConfig(stripe.APIBackend, &stripe.BackendConfig{
		URL:           stripe.String(server.URL),
		StripeContext: stripe.String("acct_platform"),
	})
	client := stripe.NewClient(TestAPIKey, stripe.WithBackends(&stripe.Backends{
		API:         backend,
		Connect:     backend,
		Uploads:     backend,
		MeterEvents: backend,
	}))
	payload := []byte(`{
		"id": "evt_123",
		"object": "v2.core.event",
		"type": "v1.product.updated",
		"context": "acct_child",
		"related_object": {
			"id": "prod_shared",
			"type": "product",
			"url": "/v1/products/prod_shared"
		}
	}`)
	p := stripe.SignedPayload{
		UnsignedPayload: stripe.UnsignedPayload{
			Payload:   payload,
			Timestamp: time.Now(),
			Secret:    "whsec_test_secret",
			Scheme:    "v1",
		},
	}
	p.Signature = stripe.ComputeSignature(p.Timestamp, p.Payload, p.Secret)
	p.Header = generateHeader(p)

	notificationContainer, err := client.ParseEventNotification(p.Payload, p.Header, p.Secret)
	assert.NoError(t, err)
	notification := notificationContainer.(*stripe.V1ProductUpdatedEventNotification)

	event, err := notification.FetchEvent(context.Background())
	assert.NoError(t, err)
	_, err = event.FetchRelatedObject(context.Background())
	assert.NoError(t, err)
}

func TestNotificationFetchHelpersUseOnlyTheEventContext(t *testing.T) {
	newBackends := map[string]func(url string) *stripe.Backends{
		"backend": func(url string) *stripe.Backends {
			backend := stripe.GetBackendWithConfig(stripe.APIBackend, &stripe.BackendConfig{
				URL:           stripe.String(url),
				StripeContext: stripe.String("acct_platform"),
			})
			return &stripe.Backends{API: backend, Connect: backend, Uploads: backend, MeterEvents: backend}
		},
		"usage-wrapped backend": func(url string) *stripe.Backends {
			backend := &stripe.UsageBackend{B: stripe.GetBackendWithConfig(stripe.APIBackend, &stripe.BackendConfig{
				URL:           stripe.String(url),
				StripeContext: stripe.String("acct_platform"),
			})}
			return &stripe.Backends{API: backend, Connect: backend, Uploads: backend, MeterEvents: backend}
		},
		"backends with config": func(url string) *stripe.Backends {
			return stripe.NewBackendsWithConfig(&stripe.BackendConfig{
				URL:           stripe.String(url),
				StripeContext: stripe.String("acct_platform"),
			})
		},
	}
	eventTypes := []string{"v1.product.updated", "unknown.event.type"}
	contexts := map[string]*string{"no context": nil, "child context": stripe.String("acct_child")}

	for backendName, newBackend := range newBackends {
		for _, eventType := range eventTypes {
			for contextName, eventContext := range contexts {
				t.Run(fmt.Sprintf("%s/%s/%s", backendName, eventType, contextName), func(t *testing.T) {
					contextJSON := "null"
					if eventContext != nil {
						contextJSON = fmt.Sprintf("%q", *eventContext)
					}
					payload := fmt.Sprintf(`{
						"id": "evt_123",
						"object": "v2.core.event",
						"type": %q,
						"context": %s,
						"related_object": {
							"id": "prod_shared",
							"type": "product",
							"url": "/v1/products/prod_shared"
						}
					}`, eventType, contextJSON)

					requests := map[string]http.Header{}
					server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						requests[r.URL.Path] = r.Header.Clone()
						switch r.URL.Path {
						case "/v2/core/events/evt_123":
							_, err := w.Write([]byte(payload))
							assert.NoError(t, err)
						case "/v1/products/prod_shared":
							_, err := w.Write([]byte(`{"id":"prod_shared","object":"product"}`))
							assert.NoError(t, err)
						default:
							t.Fatalf("unexpected request path: %s", r.URL.Path)
						}
					}))
					defer server.Close()

					client := stripe.NewClient(TestAPIKey, stripe.WithBackends(newBackend(server.URL)))
					container, err := client.ParseEventNotificationWithoutVerification([]byte(payload))
					assert.NoError(t, err)

					switch n := container.(type) {
					case *stripe.V1ProductUpdatedEventNotification:
						_, err = n.FetchEvent(context.Background())
						assert.NoError(t, err)
						_, err = n.FetchRelatedObject(context.Background())
						assert.NoError(t, err)
					case *stripe.UnknownEventNotification:
						_, err = n.FetchEvent(context.Background())
						assert.NoError(t, err)
						_, err = n.FetchRelatedObject(context.Background())
						assert.NoError(t, err)
					default:
						t.Fatalf("unexpected notification type %T", container)
					}

					assert.Len(t, requests, 2)
					for path, header := range requests {
						values, ok := header["Stripe-Context"]
						if eventContext == nil {
							assert.False(t, ok, "%s sent Stripe-Context %q", path, values)
						} else {
							assert.Equal(t, []string{*eventContext}, values, path)
						}
					}

					// The parsing client keeps its own default context.
					_, err = client.V1Products.Retrieve(context.Background(), "prod_shared", nil)
					assert.NoError(t, err)
					assert.Equal(t, []string{"acct_platform"}, requests["/v1/products/prod_shared"]["Stripe-Context"])
				})
			}
		}
	}
}

func TestFetchRelatedObjectUnknownEvent(t *testing.T) {
	// Create mock response for the V2 event retrieve call

	mockRelatedObjectResponse := `{
		"id": "bm_123",
		"object": "billing.meter",
		"display_name": "my_cool_meter"
	}`

	// Create mock server that expects a GET to /v1/billing/meters/bm_123
	// it also checks that stripe-context is correct
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1/billing/meters/bm_123", r.URL.Path)
		assert.Equal(t, "Bearer "+TestAPIKey, r.Header.Get("Authorization"))
		assert.Equal(t, "ctx_123", r.Header.Get("Stripe-Context"))
		assert.Equal(t, "event=evt_123", r.Header.Get("Stripe-Request-Trigger"))
		_, err := w.Write([]byte(mockRelatedObjectResponse))
		assert.NoError(t, err)
	}))
	defer server.Close()

	// Create client with custom backend pointing to mock server
	backend := stripe.GetBackendWithConfig(stripe.APIBackend, &stripe.BackendConfig{
		URL: stripe.String(server.URL),
	})
	client := stripe.NewClient(TestAPIKey, stripe.WithBackends(&stripe.Backends{
		API:         backend,
		Connect:     backend,
		Uploads:     backend,
		MeterEvents: backend,
	}))

	// Create a simple event payload for an unknown event type
	payload := []byte(`{
		"id": "evt_123",
		"object": "v2.core.event",
		"type": "imaginary_with_related_object",
		"context": "ctx_123",
		"related_object": {
			"id": "bm_123",
			"type": "billing.meter",
			"url": "/v1/billing/meters/bm_123"
		}
	}`)

	// Create signed payload for ParseEventNotification
	p := stripe.SignedPayload{
		UnsignedPayload: stripe.UnsignedPayload{
			Payload:   payload,
			Timestamp: time.Now(),
			Secret:    "whsec_test_secret",
			Scheme:    "v1",
		},
	}
	p.Signature = stripe.ComputeSignature(p.Timestamp, p.Payload, p.Secret)
	p.Header = generateHeader(p)

	// Parse the event notification - this will set up the client properly
	eventNotificationContainer, err := client.ParseEventNotification(p.Payload, p.Header, p.Secret)
	assert.NoError(t, err)

	eventNotification, ok := eventNotificationContainer.(*stripe.UnknownEventNotification)
	assert.True(t, ok)
	assert.NotNil(t, eventNotification)
	assert.NotNil(t, eventNotification.RelatedObject)

	relatedObjResp, err := eventNotification.FetchRelatedObject(context.TODO())
	assert.NoError(t, err)
	assert.IsType(t, &stripe.APIResource{}, relatedObjResp)

	type UnknownResponse struct {
		Object string `json:"object"`
	}

	var rawResp UnknownResponse
	err = json.Unmarshal(relatedObjResp.LastResponse.RawJSON, &rawResp)
	assert.NoError(t, err)
	assert.Equal(t, "billing.meter", rawResp.Object)
}
