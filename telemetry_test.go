package stripe

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	assert "github.com/stretchr/testify/require"
)

var uuid4Pattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type errReader struct{ err error }

func (r errReader) Read([]byte) (int, error) { return 0, r.err }
func (r errReader) Close() error             { return nil }

type timeoutError struct{}

func (timeoutError) Error() string   { return "i/o timeout" }
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }

func newTelemetryTestBackend(rt roundTripperFunc, retries int64) *BackendImplementation {
	return GetBackendWithConfig(APIBackend, &BackendConfig{
		EnableTelemetry:   Bool(true),
		HTTPClient:        &http.Client{Transport: rt},
		LeveledLogger:     nullLeveledLogger,
		MaxNetworkRetries: Int64(retries),
		URL:               String("http://example.invalid"),
	}).(*BackendImplementation)
}

func telemetryResponse(status int, requestID string, body io.ReadCloser) *http.Response {
	header := http.Header{}
	if requestID != "" {
		header.Set("Request-Id", requestID)
	}
	return &http.Response{
		StatusCode: status,
		Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Header:     header,
		Body:       body,
	}
}

func popRequestMetrics(t *testing.T, backend *BackendImplementation) requestMetrics {
	t.Helper()
	assert.Len(t, backend.requestMetricsBuffer, 1)
	return <-backend.requestMetricsBuffer
}

func TestCall_TelemetryOutcomes(t *testing.T) {
	apiErrorBody := `{"error":{"type":"invalid_request_error","message":"example-private-message"}}`

	tests := []struct {
		name          string
		roundTrip     roundTripperFunc
		wantErr       bool
		wantStatus    int
		wantError     string
		wantRequestID string
	}{
		{
			name: "success without request id",
			roundTrip: func(*http.Request) (*http.Response, error) {
				return telemetryResponse(200, "", io.NopCloser(strings.NewReader("{}"))), nil
			},
			wantStatus: 200,
		},
		{
			name: "success with request id",
			roundTrip: func(*http.Request) (*http.Response, error) {
				return telemetryResponse(201, "req_example", io.NopCloser(strings.NewReader("{}"))), nil
			},
			wantStatus:    201,
			wantRequestID: "req_example",
		},
		{
			name: "api error",
			roundTrip: func(*http.Request) (*http.Response, error) {
				return telemetryResponse(400, "req_example", io.NopCloser(strings.NewReader(apiErrorBody))), nil
			},
			wantErr:       true,
			wantStatus:    400,
			wantError:     "api_error",
			wantRequestID: "req_example",
		},
		{
			name: "non-json error response",
			roundTrip: func(*http.Request) (*http.Response, error) {
				return telemetryResponse(502, "", io.NopCloser(strings.NewReader("<html>example-private-body</html>"))), nil
			},
			wantErr:    true,
			wantStatus: 502,
			wantError:  "invalid_response",
		},
		{
			name: "invalid json success response",
			roundTrip: func(*http.Request) (*http.Response, error) {
				return telemetryResponse(200, "", io.NopCloser(strings.NewReader("invalid"))), nil
			},
			wantErr:    true,
			wantStatus: 200,
			wantError:  "invalid_response",
		},
		{
			name: "timeout before headers",
			roundTrip: func(*http.Request) (*http.Response, error) {
				return nil, timeoutError{}
			},
			wantErr:   true,
			wantError: "timeout",
		},
		{
			name: "connection error before headers",
			roundTrip: func(*http.Request) (*http.Response, error) {
				return nil, io.ErrUnexpectedEOF
			},
			wantErr:   true,
			wantError: "connection_error",
		},
		{
			name: "timeout reading body",
			roundTrip: func(*http.Request) (*http.Response, error) {
				return telemetryResponse(200, "", errReader{timeoutError{}}), nil
			},
			wantErr:    true,
			wantStatus: 200,
			wantError:  "timeout",
		},
		{
			name: "connection error reading body",
			roundTrip: func(*http.Request) (*http.Response, error) {
				return telemetryResponse(200, "", errReader{io.ErrUnexpectedEOF}), nil
			},
			wantErr:    true,
			wantStatus: 200,
			wantError:  "connection_error",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			backend := newTelemetryTestBackend(tc.roundTrip, 0)

			var resource APIResource
			err := backend.Call(http.MethodGet, "/v1/hello", "sk_test_xyz", nil, &resource)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			metrics := popRequestMetrics(t, backend)
			assert.Equal(t, tc.wantStatus, metrics.HTTPStatus)
			assert.Equal(t, tc.wantError, metrics.Error)
			assert.Equal(t, tc.wantRequestID, metrics.RequestID)
			assert.Equal(t, 0, metrics.RetryCount)
			assert.NotZero(t, metrics.RequestStartMS)
			assert.GreaterOrEqual(t, metrics.RequestDurationMS, 0)
			assert.Regexp(t, uuid4Pattern, metrics.RequestMetricID)

			encoded, err := json.Marshal(metrics)
			assert.NoError(t, err)
			assert.NotContains(t, string(encoded), "example-private")
		})
	}
}

func TestCall_TelemetryOmitsEmptyFields(t *testing.T) {
	backend := newTelemetryTestBackend(func(*http.Request) (*http.Response, error) {
		return nil, io.ErrUnexpectedEOF
	}, 0)

	var resource APIResource
	assert.Error(t, backend.Call(http.MethodGet, "/v1/hello", "sk_test_xyz", nil, &resource))

	encoded, err := json.Marshal(popRequestMetrics(t, backend))
	assert.NoError(t, err)
	var fields map[string]interface{}
	assert.NoError(t, json.Unmarshal(encoded, &fields))
	for _, key := range []string{"request_id", "http_status", "usage"} {
		assert.NotContains(t, fields, key)
	}
	for _, key := range []string{"error", "request_start_ms", "retry_count", "request_duration_ms", "request_metric_id"} {
		assert.Contains(t, fields, key)
	}
}

func TestCall_TelemetryRecordsOnlyFinalAttempt(t *testing.T) {
	for _, recovered := range []bool{false, true} {
		t.Run(fmt.Sprintf("recovered=%v", recovered), func(t *testing.T) {
			attempts := 0
			backend := newTelemetryTestBackend(func(*http.Request) (*http.Response, error) {
				attempts++
				id := fmt.Sprintf("req_attempt_%d", attempts)
				if recovered && attempts == 2 {
					return telemetryResponse(201, id, io.NopCloser(strings.NewReader("{}"))), nil
				}
				return telemetryResponse(502, id, io.NopCloser(strings.NewReader("<html></html>"))), nil
			}, 1)
			backend.networkRetriesSleep = false

			var resource APIResource
			err := backend.Call(http.MethodGet, "/v1/hello", "sk_test_xyz", nil, &resource)
			assert.Equal(t, recovered, err == nil)
			assert.Equal(t, 2, attempts)

			metrics := popRequestMetrics(t, backend)
			assert.Equal(t, "req_attempt_2", metrics.RequestID)
			assert.Equal(t, 1, metrics.RetryCount)
			if recovered {
				assert.Equal(t, 201, metrics.HTTPStatus)
				assert.Empty(t, metrics.Error)
			} else {
				assert.Equal(t, 502, metrics.HTTPStatus)
				assert.Equal(t, "invalid_response", metrics.Error)
			}
		})
	}
}

func TestCall_TelemetryRetriedConnectionErrorRecordsOnce(t *testing.T) {
	attempts := 0
	backend := newTelemetryTestBackend(func(*http.Request) (*http.Response, error) {
		attempts++
		return nil, timeoutError{}
	}, 2)
	backend.networkRetriesSleep = false

	var resource APIResource
	assert.Error(t, backend.Call(http.MethodGet, "/v1/hello", "sk_test_xyz", nil, &resource))
	assert.Equal(t, 3, attempts)

	metrics := popRequestMetrics(t, backend)
	assert.Equal(t, "timeout", metrics.Error)
	assert.Equal(t, 2, metrics.RetryCount)
}

func TestCall_TelemetryRecordedMetricIsSentWithoutRequestID(t *testing.T) {
	var telemetryHeaders []string
	requests := 0
	backend := newTelemetryTestBackend(func(r *http.Request) (*http.Response, error) {
		requests++
		telemetryHeaders = append(telemetryHeaders, r.Header.Get("X-Stripe-Client-Telemetry"))
		if requests == 1 {
			return nil, io.ErrUnexpectedEOF
		}
		return telemetryResponse(200, "", io.NopCloser(strings.NewReader("{}"))), nil
	}, 0)

	var resource APIResource
	assert.Error(t, backend.Call(http.MethodGet, "/v1/hello", "sk_test_xyz", nil, &resource))
	assert.NoError(t, backend.Call(http.MethodGet, "/v1/hello", "sk_test_xyz", nil, &resource))

	assert.Equal(t, "", telemetryHeaders[0])
	var telemetry struct {
		LastRequestMetrics requestMetrics `json:"last_request_metrics"`
	}
	assert.NoError(t, json.Unmarshal([]byte(telemetryHeaders[1]), &telemetry))
	assert.Equal(t, "connection_error", telemetry.LastRequestMetrics.Error)
	assert.Empty(t, telemetry.LastRequestMetrics.RequestID)
	assert.Zero(t, telemetry.LastRequestMetrics.HTTPStatus)
}

func TestCallStreaming_TelemetryRecordsStatusWithoutRequestID(t *testing.T) {
	backend := newTelemetryTestBackend(func(*http.Request) (*http.Response, error) {
		return telemetryResponse(200, "", io.NopCloser(strings.NewReader("streamed"))), nil
	}, 0)

	var stream APIStream
	assert.NoError(t, backend.CallStreaming(http.MethodGet, "/v1/hello", "sk_test_xyz", nil, &stream))
	defer func() { assert.NoError(t, stream.LastResponse.Body.Close()) }()

	metrics := popRequestMetrics(t, backend)
	assert.Equal(t, 200, metrics.HTTPStatus)
	assert.Empty(t, metrics.Error)
	assert.Empty(t, metrics.RequestID)
}

func TestRawRequest_TelemetryUsage(t *testing.T) {
	backend := newTelemetryTestBackend(func(*http.Request) (*http.Response, error) {
		return telemetryResponse(200, "req_raw", io.NopCloser(strings.NewReader("{}"))), nil
	}, 0)

	_, err := backend.RawRequest(http.MethodGet, "/v1/hello", "sk_test_xyz", "", nil)
	assert.NoError(t, err)

	metrics := popRequestMetrics(t, backend)
	assert.Equal(t, "req_raw", metrics.RequestID)
	assert.Equal(t, []string{"raw_request"}, metrics.Usage)
}

func TestCall_TelemetryDisabledRecordsNothing(t *testing.T) {
	backend := newTelemetryTestBackend(func(*http.Request) (*http.Response, error) {
		return nil, io.ErrUnexpectedEOF
	}, 0)
	backend.enableTelemetry = false

	var resource APIResource
	assert.Error(t, backend.Call(http.MethodGet, "/v1/hello", "sk_test_xyz", nil, &resource))
	assert.Len(t, backend.requestMetricsBuffer, 0)
}

func TestCall_TelemetryBufferFullDropsMetrics(t *testing.T) {
	backend := newTelemetryTestBackend(func(*http.Request) (*http.Response, error) {
		return telemetryResponse(200, "", io.NopCloser(strings.NewReader("{}"))), nil
	}, 0)
	for i := 0; i < telemetryBufferSize; i++ {
		backend.requestMetricsBuffer <- requestMetrics{RequestMetricID: "existing"}
	}

	var resource APIResource
	assert.NoError(t, backend.Call(http.MethodGet, "/v1/hello", "sk_test_xyz", nil, &resource))
	assert.Len(t, backend.requestMetricsBuffer, telemetryBufferSize)
}
