package stripe

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	assert "github.com/stretchr/testify/require"
)

// recordingBackend is a Backend that isn't one of the SDK's own, like the mocks
// the README describes. It records the Stripe-Context each request asks for.
type recordingBackend struct {
	mu       sync.Mutex
	contexts []*string
}

func (b *recordingBackend) record(params *Params) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if params == nil || params.StripeContext == nil {
		b.contexts = append(b.contexts, nil)
		return
	}
	b.contexts = append(b.contexts, String(*params.StripeContext))
}

func (b *recordingBackend) Call(method, path, key string, params ParamsContainer, v LastResponseSetter) error {
	b.record(params.GetParams())
	return nil
}

func (b *recordingBackend) CallStreaming(method, path, key string, params ParamsContainer, v StreamingLastResponseSetter) error {
	b.record(params.GetParams())
	return nil
}

func (b *recordingBackend) CallRaw(method, path, key string, body []byte, params *Params, v LastResponseSetter) error {
	b.record(params)
	return nil
}

func (b *recordingBackend) CallMultipart(method, path, key, boundary string, body *bytes.Buffer, params *Params, v LastResponseSetter) error {
	b.record(params)
	return nil
}

func (b *recordingBackend) SetMaxNetworkRetries(maxNetworkRetries int64) {}

// headerRecorder serves a product for every request and records each request's
// Stripe-Context header values, with ok false when the header was absent.
type headerRecorder struct {
	mu      sync.Mutex
	values  [][]string
	present []bool
}

func (h *headerRecorder) serve(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	values, ok := r.Header["Stripe-Context"]
	h.values = append(h.values, values)
	h.present = append(h.present, ok)
	h.mu.Unlock()
	_, _ = w.Write([]byte(`{"id":"prod_123","object":"product"}`))
}

func (h *headerRecorder) last(t *testing.T) ([]string, bool) {
	t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	assert.NotEmpty(t, h.values)
	return h.values[len(h.values)-1], h.present[len(h.present)-1]
}

func TestEventHandler_ClientWithoutConfigUsesEventContext(t *testing.T) {
	payloads := map[string]struct {
		payload string
		want    *string
	}{
		"event context": {v1BillingMeterPayload(), String("event_context_456")},
		"no context":    {v1BillingMeterPayloadWithNilContext(), nil},
	}

	for name, tc := range payloads {
		t.Run(name, func(t *testing.T) {
			backend := &recordingBackend{}
			client := NewClient("sk_test_1234", WithBackends(&Backends{API: backend}))
			onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
				return nil
			}
			handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)
			err := handler.OnV1BillingMeterErrorReportTriggered(func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
				_, err := client.V1Products.Retrieve(ctx, "prod_123", nil)
				return err
			})
			assert.NoError(t, err)

			err = handler.Handle(context.TODO(), []byte(tc.payload), generateTestSignature(tc.payload))
			assert.NoError(t, err)
			assert.Equal(t, []*string{tc.want}, backend.contexts)
		})
	}
}

func TestEventHandler_CallbackClientSendsOnlyTheEventContext(t *testing.T) {
	payloads := map[string]struct {
		payload string
		want    []string
	}{
		"event context": {v1BillingMeterPayload(), []string{"event_context_456"}},
		"no context":    {v1BillingMeterPayloadWithNilContext(), nil},
	}

	for name, tc := range payloads {
		t.Run(name, func(t *testing.T) {
			recorder := &headerRecorder{}
			server := httptest.NewServer(http.HandlerFunc(recorder.serve))
			defer server.Close()

			client := NewClient("sk_test_1234", WithBackends(NewBackendsWithConfig(&BackendConfig{
				URL:           String(server.URL),
				StripeContext: String("original_context_123"),
			})))
			onUnhandled := func(ctx context.Context, notif EventNotificationContainer, client *Client, details UnhandledNotificationDetails) error {
				return nil
			}
			handler := NewEventNotificationHandler(client, testWebhookSecret, onUnhandled)
			err := handler.OnV1BillingMeterErrorReportTriggered(func(ctx context.Context, event *V1BillingMeterErrorReportTriggeredEventNotification, client *Client) error {
				_, err := client.V1Products.Retrieve(ctx, "prod_123", nil)
				return err
			})
			assert.NoError(t, err)

			err = handler.Handle(context.TODO(), []byte(tc.payload), generateTestSignature(tc.payload))
			assert.NoError(t, err)
			values, ok := recorder.last(t)
			assert.Equal(t, tc.want != nil, ok, "Stripe-Context present")
			assert.Equal(t, tc.want, values)

			// The handler's own client keeps its default context.
			_, err = client.V1Products.Retrieve(context.TODO(), "prod_123", nil)
			assert.NoError(t, err)
			values, _ = recorder.last(t)
			assert.Equal(t, []string{"original_context_123"}, values)
		})
	}
}

func TestWithStripeContext_SetsAndClearsTheContext(t *testing.T) {
	recorder := &headerRecorder{}
	server := httptest.NewServer(http.HandlerFunc(recorder.serve))
	defer server.Close()

	newBackend := func() Backend {
		return GetBackendWithConfig(APIBackend, &BackendConfig{
			URL:           String(server.URL),
			StripeContext: String("acct_platform"),
		})
	}
	shapes := map[string]func() *Backends{
		"backend": func() *Backends {
			b := newBackend()
			return &Backends{API: b, Connect: b, Uploads: b, MeterEvents: b}
		},
		"usage-wrapped backend": func() *Backends {
			b := &UsageBackend{B: newBackend(), Usage: []string{"stripe_client_new"}}
			return &Backends{API: b, Connect: b, Uploads: b, MeterEvents: b}
		},
		"backends with config": func() *Backends {
			return NewBackendsWithConfig(&BackendConfig{
				URL:           String(server.URL),
				StripeContext: String("acct_platform"),
			})
		},
	}

	for name, newBackends := range shapes {
		t.Run(name, func(t *testing.T) {
			client := NewClient("sk_test_1234", WithBackends(newBackends()))
			ctx := context.TODO()

			scoped := client.withStripeContext("acct_child")
			_, err := scoped.V1Products.Retrieve(ctx, "prod_123", nil)
			assert.NoError(t, err)
			values, _ := recorder.last(t)
			assert.Equal(t, []string{"acct_child"}, values)

			// A context set on the request still wins.
			params := &ProductRetrieveParams{}
			params.SetStripeContext("acct_explicit")
			_, err = scoped.V1Products.Retrieve(ctx, "prod_123", params)
			assert.NoError(t, err)
			values, _ = recorder.last(t)
			assert.Equal(t, []string{"acct_explicit"}, values)

			// Params passed to the scoped client don't keep its context.
			reused := &ProductRetrieveParams{}
			_, err = scoped.V1Products.Retrieve(ctx, "prod_123", reused)
			assert.NoError(t, err)
			assert.Nil(t, reused.StripeContext)

			cleared := client.withStripeContext("")
			_, err = cleared.V1Products.Retrieve(ctx, "prod_123", nil)
			assert.NoError(t, err)
			_, ok := recorder.last(t)
			assert.False(t, ok, "Stripe-Context present")

			// The original client keeps its default context.
			_, err = client.V1Products.Retrieve(ctx, "prod_123", nil)
			assert.NoError(t, err)
			values, _ = recorder.last(t)
			assert.Equal(t, []string{"acct_platform"}, values)
		})
	}
}

func TestWithStripeContext_ReachesBackendsThatArentTheSDKs(t *testing.T) {
	backend := &recordingBackend{}
	client := NewClient("sk_test_1234", WithBackends(&Backends{API: backend}))
	ctx := context.TODO()

	scoped := client.withStripeContext("acct_child")
	_, err := scoped.V1Products.Retrieve(ctx, "prod_123", nil)
	assert.NoError(t, err)

	cleared := client.withStripeContext("")
	_, err = cleared.V1Products.Retrieve(ctx, "prod_123", nil)
	assert.NoError(t, err)

	assert.Equal(t, []*string{String("acct_child"), nil}, backend.contexts)
	assert.Nil(t, scoped.backends.Connect)
}

func TestWithStripeContext_CopiesTheSDKsBackends(t *testing.T) {
	inner := GetBackendWithConfig(APIBackend, &BackendConfig{
		URL:             String("https://example.test"),
		StripeContext:   String("acct_platform"),
		EnableTelemetry: Bool(true),
	}).(*BackendImplementation)
	usage := &UsageBackend{B: inner, Usage: []string{"stripe_client_new"}}
	client := NewClient("sk_test_1234", WithBackends(&Backends{API: usage}))

	scoped := client.withStripeContext("acct_child")
	scopedUsage := scoped.backends.API.(*contextBackend).B.(*UsageBackend)
	scopedInner := scopedUsage.B.(*BackendImplementation)

	assert.NotSame(t, usage, scopedUsage)
	assert.NotSame(t, inner, scopedInner)
	assert.Nil(t, scopedInner.StripeContext)
	assert.Equal(t, "acct_platform", *inner.StripeContext)

	// Settings are independent.
	inner.SetMaxNetworkRetries(7)
	assert.NotEqual(t, int64(7), scopedInner.MaxNetworkRetries)
	usage.Usage[0] = "changed"
	assert.Equal(t, []string{"stripe_client_new"}, scopedUsage.Usage)

	// The HTTP client and the telemetry buffer are shared, as documented.
	assert.Same(t, inner.HTTPClient, scopedInner.HTTPClient)
	assert.NotNil(t, inner.requestMetricsBuffer)
	assert.Equal(t, inner.requestMetricsBuffer, scopedInner.requestMetricsBuffer)
}
