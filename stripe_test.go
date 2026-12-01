package stripe

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	assert "github.com/stretchr/testify/require"
)

// A shortcut for a leveled logger that spits out all debug information (useful in tests).
var debugLeveledLogger = &LeveledLogger{
	Level: LevelDebug,
}

// For tests that produce a lot of logging or alarming error logs on a
// successful run (thereby making `go test . -test.v` quite noisy), use this
// null leveled logger instead of the debug one above.
var nullLeveledLogger = &LeveledLogger{
	Level: LevelNull,
}

//
// ---
//

func TestBearerAuth(t *testing.T) {
	c := GetBackend(APIBackend).(*BackendImplementation)
	key := "apiKey"

	req, err := c.NewRequest("", "/v1/hello", key, "", nil)
	assert.NoError(t, err)

	assert.Equal(t, "Bearer "+key, req.Header.Get("Authorization"))
}

func TestApiVersion(t *testing.T) {
	c := GetBackend(APIBackend).(*BackendImplementation)
	key := "apiKey"

	req, err := c.NewRequest("", "/v1/hello", key, "", nil)
	assert.NoError(t, err)

	assert.Equal(t, APIVersion, req.Header.Get("Stripe-Version"))
}

func TestContext(t *testing.T) {
	c := GetBackend(APIBackend).(*BackendImplementation)
	p := &Params{Context: context.Background()}

	req, err := c.NewRequest("", "/v1/hello", "", "", p)
	assert.NoError(t, err)

	// We assume that contexts are sufficiently tested in the standard library
	// and here we just check that the context sent in to `NewRequest` is
	// indeed properly set on the request that's returned.
	assert.Equal(t, p.Context, req.Context())
}

// Tests client retries.
//
// You can get pretty good visibility into what's going on by running just this
// test on verbose:
//
//	go test . -run TestDo_Retry -test.v
func TestDo_Retry(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	message := "Hello, client."
	requestNum := 0

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		assert.NoError(t, err)

		// The body should always be the same with every retry. We've
		// previously had regressions in this behavior as we switched to HTTP/2
		// and `Request` became non-reusable, so we want to check it with every
		// request.
		assert.Equal(t, "bar", r.Form.Get("foo"))

		switch requestNum {
		case 0:
			w.WriteHeader(http.StatusConflict)
			_, err := w.Write([]byte(`{"error":"Conflict (this should be retried)."}`))
			assert.NoError(t, err)

		case 1:
			response := testServerResponse{Message: message}

			data, err := json.Marshal(response)
			assert.NoError(t, err)

			_, err = w.Write(data)
			assert.NoError(t, err)

		default:
			assert.Fail(t, "Should not have reached request %v", requestNum)
		}

		requestNum++
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     nullLeveledLogger,
			MaxNetworkRetries: Int64(5),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	// Disable sleeping duration our tests.
	backend.SetNetworkRetriesSleep(false)

	request, err := backend.NewRequest(
		http.MethodPost,
		"/v1/hello",
		"sk_test_123",
		"application/x-www-form-urlencoded",
		nil,
	)
	assert.NoError(t, err)

	bodyBuffer := bytes.NewBufferString("foo=bar")
	var response testServerResponse
	err = backend.Do(request, bodyBuffer, &response)

	assert.NoError(t, err)
	assert.Equal(t, message, response.Message)

	// We should have seen exactly two requests.
	assert.Equal(t, 2, requestNum)
}

func TestDo_RetryOnAPIError(t *testing.T) {
	type testServerResponse struct {
		APIResource
	}

	requestNum := 0
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestNum++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, err := w.Write([]byte(`{"error":{"type":"api_error","message":"try again"}}`))
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     nullLeveledLogger,
			MaxNetworkRetries: Int64(2),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)
	backend.SetNetworkRetriesSleep(false)

	request, err := backend.NewRequest(http.MethodPost, "/v1/hello", "sk_test_123", "", nil)
	assert.NoError(t, err)

	var response testServerResponse
	err = backend.Do(request, nil, &response)

	var stripeErr *Error
	assert.ErrorAs(t, err, &stripeErr)
	assert.Equal(t, http.StatusServiceUnavailable, stripeErr.HTTPStatusCode)
	assert.Equal(t, "try again", stripeErr.Msg)
	assert.NotNil(t, stripeErr.LastResponse)
	assert.Equal(t, http.StatusServiceUnavailable, stripeErr.LastResponse.StatusCode)
	assert.Equal(t, 3, requestNum)
}

func TestShouldRetry(t *testing.T) {
	MaxNetworkRetries := int64(3)

	c := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			MaxNetworkRetries: Int64(MaxNetworkRetries),
		},
	).(*BackendImplementation)

	// Exceeded maximum number of retries
	t.Run("DontRetryOnExceededRetries", func(t *testing.T) {
		shouldRetry, _ := c.shouldRetry(
			nil,
			&http.Request{},
			&http.Response{},
			int(MaxNetworkRetries),
		)
		assert.False(t, shouldRetry)
	})

	// Canceled context -- don't retry
	t.Run("DontRetryOnCanceledContext", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "", nil)
		assert.NoError(t, err)

		shouldRetry, _ := c.shouldRetry(
			nil,
			req,
			&http.Response{StatusCode: http.StatusOK},
			0,
		)
		assert.False(t, shouldRetry)
	})

	// Doesn't retry most Stripe errors (they must also match a status code
	// below to be retried)
	t.Run("DontRetryOnStripeError", func(t *testing.T) {
		shouldRetry, _ := c.shouldRetry(
			&Error{Msg: "An error from Stripe"},
			&http.Request{},
			&http.Response{StatusCode: http.StatusBadRequest},
			0,
		)
		assert.False(t, shouldRetry)
	})

	// Don't retry too many redirects.
	t.Run("DontRetryOnTooManyRedirects", func(t *testing.T) {
		shouldRetry, _ := c.shouldRetry(
			&url.Error{Err: fmt.Errorf("stopped after 5 redirects")},
			&http.Request{},
			nil,
			0,
		)
		assert.False(t, shouldRetry)
	})

	// Don't retry invalid protocol scheme.
	t.Run("DontRetryOnInvalidProtocolScheme", func(t *testing.T) {
		shouldRetry, _ := c.shouldRetry(
			&url.Error{Err: fmt.Errorf("unsupported protocol scheme")},
			&http.Request{},
			nil,
			0,
		)
		assert.False(t, shouldRetry)
	})

	// Don't retry TLS certificate validation problems.
	t.Run("DontRetryOnCertificateError", func(t *testing.T) {
		shouldRetry, _ := c.shouldRetry(
			&url.Error{Err: x509.UnknownAuthorityError{}},
			&http.Request{},
			nil,
			0,
		)
		assert.False(t, shouldRetry)
	})

	// Retries most non-Stripe errors
	t.Run("RetryOnNonStripeError", func(t *testing.T) {
		shouldRetry, _ := c.shouldRetry(
			fmt.Errorf("an error"),
			&http.Request{},
			nil,
			0,
		)
		assert.True(t, shouldRetry)
	})

	// `Stripe-Should-Retry: false`
	t.Run("DontRetryOnStripeRetryHeaderFalse", func(t *testing.T) {
		shouldRetry, _ := c.shouldRetry(
			&Error{Msg: "An error from Stripe"},
			&http.Request{},
			&http.Response{
				Header: http.Header(map[string][]string{
					"Stripe-Should-Retry": {"false"},
				}),
				// Note we send status 500 here, which would normally be retried
				StatusCode: http.StatusInternalServerError,
			},
			0,
		)
		assert.False(t, shouldRetry)
	})

	// `Stripe-Should-Retry: true`
	t.Run("RetryOnStripeRetryHeaderTrue", func(t *testing.T) {
		shouldRetry, _ := c.shouldRetry(
			&Error{Msg: "An error from Stripe"},
			&http.Request{},
			&http.Response{
				Header: http.Header(map[string][]string{
					"Stripe-Should-Retry": {"true"},
				}),
				// Note we send status 400 here, which would normally not be
				// retried
				StatusCode: http.StatusBadRequest,
			},
			0,
		)
		assert.True(t, shouldRetry)
	})

	// 409 Conflict
	t.Run("RetryOn409Conflict", func(t *testing.T) {
		shouldRetry, _ := c.shouldRetry(
			&Error{Msg: "An error from Stripe"},
			&http.Request{},
			&http.Response{StatusCode: http.StatusConflict},
			0,
		)
		assert.True(t, shouldRetry)
	})

	// 429 Too Many Requests -- retry on lock timeout
	t.Run("RetryOn429TooManyRequestsLockTimeout", func(t *testing.T) {
		shouldRetry, _ := c.shouldRetry(
			&Error{Code: ErrorCodeLockTimeout, HTTPStatusCode: http.StatusTooManyRequests},
			&http.Request{},
			&http.Response{StatusCode: http.StatusTooManyRequests},
			0,
		)
		assert.True(t, shouldRetry)
	})

	// `Stripe-Should-Retry: false` takes precedence over a lock timeout.
	t.Run("DontRetryOn429LockTimeoutWithRetryHeaderFalse", func(t *testing.T) {
		shouldRetry, _ := c.shouldRetry(
			&Error{Code: ErrorCodeLockTimeout, HTTPStatusCode: http.StatusTooManyRequests},
			&http.Request{},
			&http.Response{
				Header: http.Header(map[string][]string{
					"Stripe-Should-Retry": {"false"},
				}),
				StatusCode: http.StatusTooManyRequests,
			},
			0,
		)
		assert.False(t, shouldRetry)
	})

	// 429 Too Many Requests -- don't retry normally
	t.Run("DontRetryOn429TooManyRequests", func(t *testing.T) {
		shouldRetry, _ := c.shouldRetry(
			&Error{Code: ErrorCodeRateLimit, HTTPStatusCode: http.StatusTooManyRequests},
			&http.Request{},
			&http.Response{StatusCode: http.StatusTooManyRequests},
			0,
		)
		assert.False(t, shouldRetry)
	})

	// 500 Internal Server Error -- retry
	t.Run("RetryOn500NonPost", func(t *testing.T) {
		shouldRetry, _ := c.shouldRetry(
			nil,
			&http.Request{Method: http.MethodGet},
			&http.Response{StatusCode: http.StatusInternalServerError},
			0,
		)
		assert.True(t, shouldRetry)
	})

	// 503 Service Unavailable with a V1 API error
	t.Run("RetryOn503ServiceUnavailableV1Error", func(t *testing.T) {
		shouldRetry, _ := c.shouldRetry(
			&Error{HTTPStatusCode: http.StatusServiceUnavailable},
			&http.Request{},
			&http.Response{StatusCode: http.StatusServiceUnavailable},
			0,
		)
		assert.True(t, shouldRetry)
	})

	// 503 Service Unavailable with a V2 API error
	t.Run("RetryOn503ServiceUnavailableV2Error", func(t *testing.T) {
		shouldRetry, _ := c.shouldRetry(
			&V2RawError{HTTPStatusCode: http.StatusServiceUnavailable},
			&http.Request{},
			&http.Response{StatusCode: http.StatusServiceUnavailable},
			0,
		)
		assert.True(t, shouldRetry)
	})
}

func TestDo_RetryOnTimeout(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	timeout := time.Second
	var counter uint32

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddUint32(&counter, 1)
		time.Sleep(timeout)
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     nullLeveledLogger,
			MaxNetworkRetries: Int64(1),
			URL:               String(testServer.URL),
			HTTPClient:        &http.Client{Timeout: timeout / 2},
		},
	).(*BackendImplementation)

	backend.SetNetworkRetriesSleep(false)

	request, err := backend.NewRequest(
		http.MethodPost,
		"/v1/hello",
		"sk_test_123",
		"application/x-www-form-urlencoded",
		nil,
	)
	assert.NoError(t, err)

	var body = bytes.NewBufferString("foo=bar")
	var response testServerResponse

	err = backend.Do(request, body, &response)

	assert.Error(t, err)
	// timeout should not prevent retry
	assert.Equal(t, uint32(2), atomic.LoadUint32(&counter))
}

func TestDo_LastResponsePopulated(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	message := "Hello, client."
	expectedResponse := testServerResponse{Message: message}
	rawJSON, err := json.Marshal(expectedResponse)
	assert.NoError(t, err)

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Idempotency-Key", "key_123")
		w.Header().Set("Other-Header", "other_header")
		w.Header().Set("Request-Id", "req_123")

		w.WriteHeader(http.StatusCreated)
		_, err = w.Write(rawJSON)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	request, err := backend.NewRequest(
		http.MethodGet,
		"/v1/hello",
		"sk_test_123",
		"application/x-www-form-urlencoded",
		nil,
	)
	assert.NoError(t, err)

	var resource testServerResponse
	err = backend.Do(request, nil, &resource)
	assert.NoError(t, err)
	assert.Equal(t, message, resource.Message)

	assert.Equal(t, "key_123", resource.LastResponse.IdempotencyKey)
	assert.Equal(t, "other_header", resource.LastResponse.Header.Get("Other-Header"))
	assert.Equal(t, rawJSON, resource.LastResponse.RawJSON)
	assert.Equal(t, "req_123", resource.LastResponse.RequestID)
	assert.Equal(t,
		fmt.Sprintf("%v %v", http.StatusCreated, http.StatusText(http.StatusCreated)),
		resource.LastResponse.Status)
	assert.Equal(t, http.StatusCreated, resource.LastResponse.StatusCode)
}

func TestDo_StripeNoticeHeaderLogged(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	noticeMessage := "This is a notice from Stripe."

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Stripe-Notice", noticeMessage)

		data, err := json.Marshal(testServerResponse{Message: "Hello, client."})
		assert.NoError(t, err)

		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	var stderr bytes.Buffer
	warnLogger := &LeveledLogger{
		Level:          LevelWarn,
		stderrOverride: &stderr,
	}

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     warnLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	request, err := backend.NewRequest(http.MethodGet, "/v1/hello", "sk_test_123", "application/x-www-form-urlencoded", nil)
	assert.NoError(t, err)

	var response testServerResponse
	err = backend.Do(request, nil, &response)
	assert.NoError(t, err)

	assert.Contains(t, stderr.String(), noticeMessage)
}

func TestBuildStripeNoticeMessage(t *testing.T) {
	t.Run("TellsHumanHowToSuppressNotices", func(t *testing.T) {
		message := buildStripeNoticeMessage("test notice", func(string) (string, bool) {
			return "", false
		})
		assert.Equal(t, "test notice\n"+stripeNoticeSuppressionMessage, message)
	})

	for _, value := range []string{"true", "TRUE"} {
		t.Run("SuppressesHumanNoticeFor"+value, func(t *testing.T) {
			message := buildStripeNoticeMessage("test notice", func(key string) (string, bool) {
				if key == "STRIPE_SUPPRESS_NOTICES" {
					return value, true
				}
				return "", false
			})
			assert.Empty(t, message)
		})
	}

	for _, value := range []string{"", "false", "1", "invalid"} {
		t.Run("DoesNotSuppressHumanNoticeFor"+value, func(t *testing.T) {
			message := buildStripeNoticeMessage("test notice", func(key string) (string, bool) {
				if key == "STRIPE_SUPPRESS_NOTICES" {
					return value, true
				}
				return "", false
			})
			assert.Equal(t, "test notice\n"+stripeNoticeSuppressionMessage, message)
		})
	}

	t.Run("DoesNotSuppressAIAgentNotice", func(t *testing.T) {
		message := buildStripeNoticeMessage("test notice", func(key string) (string, bool) {
			switch key {
			case "STRIPE_SUPPRESS_NOTICES":
				return "true", true
			case "CODEX_SANDBOX":
				return "1", true
			default:
				return "", false
			}
		})
		assert.Equal(t, "test notice", message)
	})
}

func TestDo_StripeNoticeHeaderAbsent(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := json.Marshal(testServerResponse{Message: "Hello, client."})
		assert.NoError(t, err)

		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	var stderr bytes.Buffer
	warnLogger := &LeveledLogger{
		Level:          LevelWarn,
		stderrOverride: &stderr,
	}

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     warnLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	request, err := backend.NewRequest(http.MethodGet, "/v1/hello", "sk_test_123", "application/x-www-form-urlencoded", nil)
	assert.NoError(t, err)

	var response testServerResponse
	err = backend.Do(request, nil, &response)
	assert.NoError(t, err)

	assert.Equal(t, "", stderr.String())
}

// Test that telemetry metrics are not sent when telemetry is disabled
func TestCall_TelemetryDisabled(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	message := "Hello, client."
	requestNum := 0

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// none of the requests should include telemetry metrics
		assert.Equal(t, r.Header.Get("X-Stripe-Client-Telemetry"), "")

		response := testServerResponse{Message: message}

		data, err := json.Marshal(response)
		assert.NoError(t, err)

		_, err = w.Write(data)
		assert.NoError(t, err)

		requestNum++
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			EnableTelemetry:   Bool(false),
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	// When telemetry is enabled, the metrics for a request are sent with the
	// _next_ request via the `X-Stripe-Client-Telemetry header`. To test that
	// metrics aren't being sent, we need to fire off two requests in sequence.
	for i := 0; i < 2; i++ {
		var response testServerResponse
		err := backend.Call(http.MethodGet, "/v1/hello", "sk_test_xyz", nil, &response)

		assert.NoError(t, err)
		assert.Equal(t, message, response.Message)
	}

	// We should have seen exactly two requests.
	assert.Equal(t, 2, requestNum)
}

// Test that telemetry metrics are sent on subsequent requests when
// EnableTelemetry = true.
func TestCall_TelemetryEnabled(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	type requestTelemetry struct {
		LastRequestMetrics requestMetrics `json:"last_request_metrics"`
	}

	message := "Hello, client."
	requestNum := 0

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestNum++

		telemetryStr := r.Header.Get("X-Stripe-Client-Telemetry")
		switch requestNum {
		case 1:
			// the first request should not receive any metrics
			assert.Equal(t, telemetryStr, "")
			time.Sleep(21 * time.Millisecond)
		case 2, 4:
			assert.Empty(t, telemetryStr, "disabled requests should not send metrics")
		case 3:
			assert.True(t, len(telemetryStr) > 0, "telemetryStr should not be empty")

			var telemetry requestTelemetry
			// the telemetry should properly unmarshal into RequestTelemetry
			err := json.Unmarshal([]byte(telemetryStr), &telemetry)
			assert.NoError(t, err)

			// The enabled follow-up should report its own previous request.
			assert.Equal(t, telemetry.LastRequestMetrics.RequestID, "req_1")
			assert.True(t, telemetry.LastRequestMetrics.RequestDurationMS > 20,
				"request_duration_ms should be > 20ms")

			// The enabled follow-up should retain the expected usage.
			assert.ElementsMatch(t, telemetry.LastRequestMetrics.Usage, []string{"llama", "bufo"})

			assert.Equal(t, http.StatusOK, telemetry.LastRequestMetrics.HTTPStatus)
			assert.Empty(t, telemetry.LastRequestMetrics.Error)
			assert.NotZero(t, telemetry.LastRequestMetrics.RequestStartMS)
			assert.Equal(t, 0, telemetry.LastRequestMetrics.RetryCount)
			assert.Regexp(t, uuid4Pattern, telemetry.LastRequestMetrics.RequestMetricID)
		default:
			assert.Fail(t, "Should not have reached request %v", requestNum)
		}

		w.Header().Set("Request-Id", fmt.Sprintf("req_%d", requestNum))
		response := testServerResponse{Message: message}

		data, err := json.Marshal(response)
		assert.NoError(t, err)

		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			EnableTelemetry:   Bool(true),
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	type myCreateParams struct {
		Params `form:"*"`
		Foo    string `form:"foo"`
	}
	params := &myCreateParams{
		Foo: "bar",
	}
	params.InternalSetUsage([]string{"llama", "bufo"})
	disabledBackend := GetBackendWithConfig(APIBackend, &BackendConfig{
		EnableTelemetry:   Bool(false),
		LeveledLogger:     debugLeveledLogger,
		MaxNetworkRetries: Int64(0),
		URL:               String(testServer.URL),
	}).(*BackendImplementation)
	for i := 0; i < 2; i++ {
		for _, client := range []*BackendImplementation{backend, disabledBackend} {
			var response testServerResponse
			err := client.Call(http.MethodGet, "/v1/hello", "", params, &response)

			assert.NoError(t, err)
			assert.Equal(t, message, response.Message)
		}
	}

	assert.Equal(t, 4, requestNum)
}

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
	defer stream.LastResponse.Body.Close()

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

// This test does not perform any super valuable assertions - instead, it checks
// that our logic for buffering requestMetrics when EnableTelemetry = true does
// not trigger any data races. This test should pass when the -race flag is
// passed to `go test`.
func TestCall_TelemetryEnabledNoDataRace(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	message := "Hello, client."
	var requestNum int32

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := atomic.AddInt32(&requestNum, 1)

		w.Header().Set("Request-Id", fmt.Sprintf("req_%d", reqID))
		response := testServerResponse{Message: message}

		data, err := json.Marshal(response)
		assert.NoError(t, err)

		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			EnableTelemetry:   Bool(true),
			LeveledLogger:     nullLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	times := 20 // 20 > telemetryBufferSize, so some metrics could be discarded
	done := make(chan struct{})

	for i := 0; i < times; i++ {
		go func() {
			var response testServerResponse
			err := backend.Call(http.MethodGet, "/v1/hello", "sk_test_xyz", nil, &response)

			assert.NoError(t, err)
			assert.Equal(t, message, response.Message)

			done <- struct{}{}
		}()
	}

	for i := 0; i < times; i++ {
		<-done
	}

	assert.Equal(t, int32(times), requestNum)
}

// Test that a GET to a v2 endpoint works and is sent with
// the correct query parameters
func TestCall_V2PathGet(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	message := "Hello, client."

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, r.Method, http.MethodGet)
		assert.Equal(t, r.URL.Path, "/v2/hello")
		assert.Equal(t, r.URL.Query().Get("foo"), "bar")

		data, err := json.Marshal(testServerResponse{Message: message})
		assert.NoError(t, err)

		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			EnableTelemetry:   Bool(true),
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	)

	type myCreateParams struct {
		Params `form:"*"`
		Foo    string `form:"foo" json:"foo"`
	}
	params := &myCreateParams{
		Foo: "bar",
	}

	var response testServerResponse
	err := backend.Call(http.MethodGet, "/v2/hello", "sk_test_xyz", params, &response)

	assert.NoError(t, err)
	assert.Equal(t, message, response.Message)
}

// Test that a POST to a v2 endpoint works and is sent with
// the correct JSON contentType
func TestCall_V2PathPost(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	message := "Hello, client."

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, r.Method, http.MethodPost)
		assert.Equal(t, r.URL.Path, "/v2/hello")
		assert.Equal(t, r.Header.Get("Content-Type"), "application/json")

		var p map[string]string
		err := json.NewDecoder(r.Body).Decode(&p)
		assert.NoError(t, err)
		assert.Equal(t, p["foo"], "bar")

		data, err := json.Marshal(testServerResponse{Message: message})
		assert.NoError(t, err)

		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			EnableTelemetry:   Bool(true),
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	)

	type myCreateParams struct {
		Params `form:"*"`
		Foo    string `form:"foo" json:"foo"`
	}
	params := &myCreateParams{
		Foo: "bar",
	}

	var response testServerResponse
	err := backend.Call(http.MethodPost, "/v2/hello", "sk_test_xyz", params, &response)

	assert.NoError(t, err)
	assert.Equal(t, message, response.Message)
}

// Test that a POST to a v2 endpoint works and is sent with an empty body
// when params are nil
func TestCall_V2PathPostNilParams(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	message := "Hello, client."

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, r.Method, http.MethodPost)
		assert.Equal(t, r.URL.Path, "/v2/hello")
		assert.Equal(t, r.Header.Get("Content-Type"), "application/json")

		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.Equal(t, body, []byte{})

		data, err := json.Marshal(testServerResponse{Message: message})
		assert.NoError(t, err)

		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			EnableTelemetry:   Bool(true),
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	)

	var response testServerResponse
	err := backend.Call(http.MethodPost, "/v2/hello", "sk_test_xyz", nil, &response)

	assert.NoError(t, err)
	assert.Equal(t, message, response.Message)
}

// Test that UnsetFields causes explicit null values in v2 JSON POST body
func TestCall_V2PathPostUnsetFields(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	message := "Hello, client."

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v2/hello", r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)

		var raw map[string]json.RawMessage
		err = json.Unmarshal(body, &raw)
		assert.NoError(t, err)

		// "foo" should be present with value "bar"
		assert.Equal(t, `"bar"`, string(raw["foo"]))
		// "description" should be explicitly null
		assert.Equal(t, "null", string(raw["description"]))
		// "baz" (nil pointer, not in UnsetFields) should NOT be present
		_, bazPresent := raw["baz"]
		assert.False(t, bazPresent, "baz should not be present in JSON")

		data, err := json.Marshal(testServerResponse{Message: message})
		assert.NoError(t, err)
		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			EnableTelemetry:   Bool(true),
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	)

	type myUpdateParams struct {
		Params      `form:"*"`
		Foo         string   `form:"foo" json:"foo"`
		Description *string  `form:"description" json:"description,omitempty"`
		Baz         *string  `form:"baz" json:"baz,omitempty"`
		UnsetFields []string `form:"-" json:"-"`
	}
	params := &myUpdateParams{
		Foo: "bar",
		// Description and Baz are both nil
	}
	params.UnsetFields = append(params.UnsetFields, "description") // Explicitly send null for description

	var response testServerResponse
	err := backend.Call(http.MethodPost, "/v2/hello", "sk_test_xyz", params, &response)

	assert.NoError(t, err)
	assert.Equal(t, message, response.Message)
}

// Test that UnsetFields sends field= (empty string) in v1 form-encoded requests
func TestCall_V1PathPostUnsetFields(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v1/hello", r.URL.Path)

		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		bodyStr := string(body)

		// "foo" should be present with value "bar"
		assert.Contains(t, bodyStr, "foo=bar")
		// "description" should be present as empty string (description=)
		assert.Contains(t, bodyStr, "description=")
		// but "description" should NOT have a value after the =
		// Parse to verify the value is empty
		vals, err := url.ParseQuery(bodyStr)
		assert.NoError(t, err)
		assert.Equal(t, "", vals.Get("description"))

		data, err := json.Marshal(testServerResponse{Message: "ok"})
		assert.NoError(t, err)
		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			EnableTelemetry:   Bool(true),
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	)

	type myParams struct {
		Params      `form:"*"`
		Foo         string   `form:"foo" json:"foo"`
		Description *string  `form:"description" json:"description,omitempty"`
		UnsetFields []string `form:"-" json:"-"`
	}
	params := &myParams{
		Foo: "bar",
	}
	params.UnsetFields = append(params.UnsetFields, "description") // Should send description= in v1

	var response testServerResponse
	err := backend.Call(http.MethodPost, "/v1/hello", "sk_test_xyz", params, &response)

	assert.NoError(t, err)
}

// Test marshalV2JSON directly
func TestMarshalV2JSON(t *testing.T) {
	type testParams struct {
		Params      `form:"*"`
		Name        *string  `form:"name" json:"name,omitempty"`
		Description *string  `form:"description" json:"description,omitempty"`
		Amount      *int64   `form:"amount" json:"amount,omitempty"`
		UnsetFields []string `form:"-" json:"-"`
	}

	t.Run("decimal fields are always quoted", func(t *testing.T) {
		type nestedParams struct {
			Amount *decimal.Decimal `json:"amount,omitempty"`
		}
		type decimalParams struct {
			Params `form:"*"`
			Detail *nestedParams   `json:"detail,omitempty"`
			Items  []*nestedParams `json:"items,omitempty"`
		}

		oldMarshalJSONWithoutQuotes := decimal.MarshalJSONWithoutQuotes
		decimal.MarshalJSONWithoutQuotes = true
		t.Cleanup(func() {
			decimal.MarshalJSONWithoutQuotes = oldMarshalJSONWithoutQuotes
		})

		value := decimal.RequireFromString("12345678901234567890.123456789012")
		params := &decimalParams{
			Detail: &nestedParams{Amount: &value},
			Items:  []*nestedParams{{Amount: &value}},
		}
		data, err := marshalV2JSON(params)
		assert.NoError(t, err)
		assert.JSONEq(t, `{
			"detail": {"amount": "12345678901234567890.123456789012"},
			"items": [{"amount": "12345678901234567890.123456789012"}]
		}`, string(data))
	})

	t.Run("without UnsetFields", func(t *testing.T) {
		params := &testParams{
			Name: String("test"),
		}
		data, err := marshalV2JSON(params)
		assert.NoError(t, err)

		var raw map[string]json.RawMessage
		err = json.Unmarshal(data, &raw)
		assert.NoError(t, err)

		assert.Equal(t, `"test"`, string(raw["name"]))
		_, hasDesc := raw["description"]
		assert.False(t, hasDesc, "description should not be present")
	})

	t.Run("with extra values", func(t *testing.T) {
		params := &testParams{Name: String("test")}
		params.AddExtra("future", "value")
		params.AddExtra("repeated", "one")
		params.AddExtra("repeated", "two")

		data, err := marshalV2JSON(params)
		assert.NoError(t, err)
		assert.JSONEq(t, `{
			"name": "test",
			"future": "value",
			"repeated": ["one", "two"]
		}`, string(data))
	})

	t.Run("with UnsetFields", func(t *testing.T) {
		params := &testParams{
			Name: String("test"),
		}
		params.UnsetFields = append(params.UnsetFields, "description")
		params.UnsetFields = append(params.UnsetFields, "amount")

		data, err := marshalV2JSON(params)
		assert.NoError(t, err)

		var raw map[string]json.RawMessage
		err = json.Unmarshal(data, &raw)
		assert.NoError(t, err)

		assert.Equal(t, `"test"`, string(raw["name"]))
		assert.Equal(t, "null", string(raw["description"]))
		assert.Equal(t, "null", string(raw["amount"]))
	})

	t.Run("UnsetFields overrides set values", func(t *testing.T) {
		params := &testParams{
			Name:        String("test"),
			Description: String("a description"),
		}
		params.UnsetFields = append(params.UnsetFields, "description") // UnsetFields overrides even if set

		data, err := marshalV2JSON(params)
		assert.NoError(t, err)

		var raw map[string]json.RawMessage
		err = json.Unmarshal(data, &raw)
		assert.NoError(t, err)

		// UnsetFields takes precedence — user explicitly asked for null
		assert.Equal(t, "null", string(raw["description"]))
	})

	t.Run("nested struct UnsetFields", func(t *testing.T) {
		type nestedDetails struct {
			Comment     *string  `json:"comment,omitempty"`
			Feedback    *string  `json:"feedback,omitempty"`
			UnsetFields []string `form:"-" json:"-"`
		}
		type outerParams struct {
			Params      `form:"*"`
			Name        *string        `json:"name,omitempty"`
			Details     *nestedDetails `json:"details,omitempty"`
			UnsetFields []string       `form:"-" json:"-"`
		}

		params := &outerParams{
			Name: String("test"),
			Details: &nestedDetails{
				Feedback: String("too_expensive"),
			},
		}
		params.UnsetFields = append(params.UnsetFields, "name") // root-level empty
		params.Details.UnsetFields = append(params.Details.UnsetFields, "comment")

		data, err := marshalV2JSON(params)
		assert.NoError(t, err)

		var raw map[string]json.RawMessage
		err = json.Unmarshal(data, &raw)
		assert.NoError(t, err)

		// Root-level: "name" should be null
		assert.Equal(t, "null", string(raw["name"]))

		// Nested: "details.comment" should be null, "details.feedback" should be present
		var details map[string]json.RawMessage
		err = json.Unmarshal(raw["details"], &details)
		assert.NoError(t, err)
		assert.Equal(t, "null", string(details["comment"]))
		assert.Equal(t, `"too_expensive"`, string(details["feedback"]))
	})

	t.Run("deeply nested UnsetFields", func(t *testing.T) {
		type innerSettings struct {
			Threshold   *int64   `json:"threshold,omitempty"`
			UnsetFields []string `form:"-" json:"-"`
		}
		type midLevel struct {
			Settings    *innerSettings `json:"settings,omitempty"`
			Mode        *string        `json:"mode,omitempty"`
			UnsetFields []string       `form:"-" json:"-"`
		}
		type rootParams struct {
			Params  `form:"*"`
			Details *midLevel `json:"details,omitempty"`
		}

		params := &rootParams{
			Details: &midLevel{
				Mode:     String("auto"),
				Settings: &innerSettings{},
			},
		}
		params.Details.UnsetFields = append(params.Details.UnsetFields, "mode")
		params.Details.Settings.UnsetFields = append(params.Details.Settings.UnsetFields, "threshold")

		data, err := marshalV2JSON(params)
		assert.NoError(t, err)

		var raw map[string]json.RawMessage
		err = json.Unmarshal(data, &raw)
		assert.NoError(t, err)

		var details map[string]json.RawMessage
		err = json.Unmarshal(raw["details"], &details)
		assert.NoError(t, err)
		assert.Equal(t, "null", string(details["mode"]))

		var settings map[string]json.RawMessage
		err = json.Unmarshal(details["settings"], &settings)
		assert.NoError(t, err)
		assert.Equal(t, "null", string(settings["threshold"]))
	})

	t.Run("slice element UnsetFields", func(t *testing.T) {
		type lineItem struct {
			Price       *string  `json:"price,omitempty"`
			Quantity    *int64   `json:"quantity,omitempty"`
			UnsetFields []string `form:"-" json:"-"`
		}
		type rootParams struct {
			Params    `form:"*"`
			LineItems []*lineItem `json:"line_items,omitempty"`
		}

		params := &rootParams{
			LineItems: []*lineItem{
				{Price: String("price_123"), Quantity: Int64(2)},
				{Price: String("price_456")},
			},
		}
		// Unset quantity on the second element
		params.LineItems[1].UnsetFields = append(params.LineItems[1].UnsetFields, "quantity")

		data, err := marshalV2JSON(params)
		assert.NoError(t, err)

		var raw map[string]json.RawMessage
		err = json.Unmarshal(data, &raw)
		assert.NoError(t, err)

		var items []json.RawMessage
		err = json.Unmarshal(raw["line_items"], &items)
		assert.NoError(t, err)
		assert.Len(t, items, 2)

		// First element: quantity is set, should not be null
		var item0 map[string]json.RawMessage
		err = json.Unmarshal(items[0], &item0)
		assert.NoError(t, err)
		assert.Equal(t, `"price_123"`, string(item0["price"]))
		assert.Equal(t, `2`, string(item0["quantity"]))

		// Second element: quantity should be null via UnsetFields
		var item1 map[string]json.RawMessage
		err = json.Unmarshal(items[1], &item1)
		assert.NoError(t, err)
		assert.Equal(t, `"price_456"`, string(item1["price"]))
		assert.Equal(t, "null", string(item1["quantity"]))
	})
}

// Test nested UnsetFields with v1 form encoding (bracket notation)
func TestCall_V1PathPostNestedUnsetFields(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		bodyStr := string(body)

		// Root-level: "description=" should be present
		vals, err := url.ParseQuery(bodyStr)
		assert.NoError(t, err)
		assert.Equal(t, "", vals.Get("description"))
		assert.Contains(t, bodyStr, "description=")

		// Nested: "details[comment]=" should be present (stripe form encoder
		// uses literal brackets, not percent-encoded)
		assert.Equal(t, "", vals.Get("details[comment]"))
		assert.Contains(t, bodyStr, "details[comment]=")

		// "details[feedback]" should have a value
		assert.Equal(t, "too_slow", vals.Get("details[feedback]"))

		data, err := json.Marshal(testServerResponse{Message: "ok"})
		assert.NoError(t, err)
		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	)

	type nestedDetails struct {
		Comment     *string  `form:"comment" json:"comment,omitempty"`
		Feedback    *string  `form:"feedback" json:"feedback,omitempty"`
		UnsetFields []string `form:"-" json:"-"`
	}
	type myParams struct {
		Params      `form:"*"`
		Description *string        `form:"description" json:"description,omitempty"`
		Details     *nestedDetails `form:"details" json:"details,omitempty"`
		UnsetFields []string       `form:"-" json:"-"`
	}
	params := &myParams{
		Details: &nestedDetails{
			Feedback: String("too_slow"),
		},
	}
	params.UnsetFields = append(params.UnsetFields, "description")
	params.Details.UnsetFields = append(params.Details.UnsetFields, "comment")

	var response testServerResponse
	err := backend.Call(http.MethodPost, "/v1/hello", "sk_test_xyz", params, &response)
	assert.NoError(t, err)
}

// Test nested UnsetFields with v2 JSON encoding (end-to-end via Call)
func TestCall_V2PathPostNestedUnsetFields(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)

		var raw map[string]json.RawMessage
		err = json.Unmarshal(body, &raw)
		assert.NoError(t, err)

		// Root-level: "description" should be null
		assert.Equal(t, "null", string(raw["description"]))

		// Nested: "details.comment" should be null
		var details map[string]json.RawMessage
		err = json.Unmarshal(raw["details"], &details)
		assert.NoError(t, err)
		assert.Equal(t, "null", string(details["comment"]))
		assert.Equal(t, `"too_slow"`, string(details["feedback"]))

		data, err := json.Marshal(testServerResponse{Message: "ok"})
		assert.NoError(t, err)
		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	)

	type nestedDetails struct {
		Comment     *string  `form:"comment" json:"comment,omitempty"`
		Feedback    *string  `form:"feedback" json:"feedback,omitempty"`
		UnsetFields []string `form:"-" json:"-"`
	}
	type myParams struct {
		Params      `form:"*"`
		Description *string        `form:"description" json:"description,omitempty"`
		Details     *nestedDetails `form:"details" json:"details,omitempty"`
		UnsetFields []string       `form:"-" json:"-"`
	}
	params := &myParams{
		Details: &nestedDetails{
			Feedback: String("too_slow"),
		},
	}
	params.UnsetFields = append(params.UnsetFields, "description")
	params.Details.UnsetFields = append(params.Details.UnsetFields, "comment")

	var response testServerResponse
	err := backend.Call(http.MethodPost, "/v2/hello", "sk_test_xyz", params, &response)
	assert.NoError(t, err)
}

// Test UnsetFields on slice element params with v1 form encoding
func TestCall_V1PathPostSliceElementUnsetFields(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		bodyStr := string(body)

		vals, err := url.ParseQuery(bodyStr)
		assert.NoError(t, err)

		// First item: price set, no unset
		assert.Equal(t, "price_123", vals.Get("line_items[0][price]"))

		// Second item: price set, tax_rates cleared via UnsetFields
		assert.Equal(t, "price_456", vals.Get("line_items[1][price]"))
		assert.Equal(t, "", vals.Get("line_items[1][tax_rates]"))
		assert.Contains(t, bodyStr, "line_items[1][tax_rates]=")

		data, err := json.Marshal(testServerResponse{Message: "ok"})
		assert.NoError(t, err)
		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	)

	type lineItem struct {
		Price       *string  `form:"price" json:"price,omitempty"`
		TaxRates    *string  `form:"tax_rates" json:"tax_rates,omitempty"`
		UnsetFields []string `form:"-" json:"-"`
	}
	type myParams struct {
		Params    `form:"*"`
		LineItems []*lineItem `form:"line_items" json:"line_items,omitempty"`
	}
	params := &myParams{
		LineItems: []*lineItem{
			{Price: String("price_123")},
			{Price: String("price_456")},
		},
	}
	params.LineItems[1].UnsetFields = append(params.LineItems[1].UnsetFields, "tax_rates")

	var response testServerResponse
	err := backend.Call(http.MethodPost, "/v1/hello", "sk_test_xyz", params, &response)
	assert.NoError(t, err)
}

// Test UnsetFields on slice element params with v2 JSON encoding
func TestCall_V2PathPostSliceElementUnsetFields(t *testing.T) {
	type testServerResponse struct {
		APIResource
		Message string `json:"message"`
	}

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)

		var raw map[string]json.RawMessage
		err = json.Unmarshal(body, &raw)
		assert.NoError(t, err)

		var items []json.RawMessage
		err = json.Unmarshal(raw["line_items"], &items)
		assert.NoError(t, err)
		assert.Len(t, items, 2)

		// First item: normal, no nulls
		var item0 map[string]json.RawMessage
		err = json.Unmarshal(items[0], &item0)
		assert.NoError(t, err)
		assert.Equal(t, `"price_123"`, string(item0["price"]))
		_, hasTax0 := item0["tax_rates"]
		assert.False(t, hasTax0)

		// Second item: tax_rates should be null
		var item1 map[string]json.RawMessage
		err = json.Unmarshal(items[1], &item1)
		assert.NoError(t, err)
		assert.Equal(t, `"price_456"`, string(item1["price"]))
		assert.Equal(t, "null", string(item1["tax_rates"]))

		data, err := json.Marshal(testServerResponse{Message: "ok"})
		assert.NoError(t, err)
		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	)

	type lineItem struct {
		Price       *string  `form:"price" json:"price,omitempty"`
		TaxRates    *string  `form:"tax_rates" json:"tax_rates,omitempty"`
		UnsetFields []string `form:"-" json:"-"`
	}
	type myParams struct {
		Params    `form:"*"`
		LineItems []*lineItem `form:"line_items" json:"line_items,omitempty"`
	}
	params := &myParams{
		LineItems: []*lineItem{
			{Price: String("price_123")},
			{Price: String("price_456")},
		},
	}
	params.LineItems[1].UnsetFields = append(params.LineItems[1].UnsetFields, "tax_rates")

	var response testServerResponse
	err := backend.Call(http.MethodPost, "/v2/hello", "sk_test_xyz", params, &response)
	assert.NoError(t, err)
}

func TestDo_Redaction(t *testing.T) {
	type testServerResponse struct {
		Error *Error `json:"error"`
	}

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		w.WriteHeader(402)
		data, err := json.Marshal(testServerResponse{Error: &Error{PaymentIntent: &PaymentIntent{ClientSecret: "SHOULDBEREDACTED"}}})
		assert.NoError(t, err)

		_, err = w.Write(data)
		assert.NoError(t, err)

	}))
	defer testServer.Close()

	var logs bytes.Buffer
	logger := &LeveledLogger{Level: LevelDebug, stderrOverride: &logs, stdoutOverride: &logs}

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			EnableTelemetry:   Bool(true),
			LeveledLogger:     logger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	request, err := backend.NewRequest(
		http.MethodGet,
		"/v1/hello",
		"sk_test_123",
		"application/x-www-form-urlencoded",
		nil,
	)
	assert.NoError(t, err)

	var response Charge
	err = backend.Do(request, nil, &response)
	assert.Error(t, err)

	assert.NotContains(t, logs.String(), "SHOULDBEREDACTED")
	assert.Contains(t, logs.String(), "REDACTED")
}

func TestDoStreaming(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		data := []byte("hello")

		var err error
		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	var logs bytes.Buffer
	logger := &LeveledLogger{Level: LevelDebug, stderrOverride: &logs, stdoutOverride: &logs}

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			EnableTelemetry:   Bool(true),
			LeveledLogger:     logger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	type streamingResource struct {
		APIStream
	}

	response := streamingResource{}
	err := backend.CallStreaming(
		http.MethodGet,
		"/v1/pdf",
		"sk_test_123",
		nil,
		&response,
	)
	assert.NoError(t, err)
	result, err := io.ReadAll(response.LastResponse.Body)
	assert.NoError(t, err)
	err = response.LastResponse.Body.Close()
	assert.NoError(t, err)
	assert.Equal(t, "hello", string(result))
}

func TestDoStreaming_ParsableError(t *testing.T) {
	type testServerResponse struct {
		Error *Error `json:"error"`
	}
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		var data []byte
		var err error
		data, err = json.Marshal(testServerResponse{Error: &Error{Msg: "Text of error"}})
		assert.NoError(t, err)

		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	var logs bytes.Buffer
	logger := &LeveledLogger{Level: LevelDebug, stderrOverride: &logs, stdoutOverride: &logs}

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			EnableTelemetry:   Bool(true),
			LeveledLogger:     logger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	type streamingResource struct {
		APIStream
	}

	response := streamingResource{}
	err := backend.CallStreaming(
		http.MethodGet,
		"/v1/pdf",
		"sk_test_123",
		nil,
		&response,
	)
	assert.NotNil(t, err)
	stripeErr, ok := err.(*Error)
	assert.True(t, ok)
	assert.Equal(t, stripeErr.Msg, "Text of error")
}

func TestDoStreaming_UnparsableError(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		var data []byte
		var err error
		data = []byte("{invalid json}")

		_, err = w.Write(data)
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	var logs bytes.Buffer
	logger := &LeveledLogger{Level: LevelDebug, stderrOverride: &logs, stdoutOverride: &logs}

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			EnableTelemetry:   Bool(true),
			LeveledLogger:     logger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	type streamingResource struct {
		APIStream
	}

	response := streamingResource{}
	err := backend.CallStreaming(
		http.MethodGet,
		"/v1/pdf",
		"sk_test_123",
		nil,
		&response,
	)
	assert.NotNil(t, err)
	_, ok := err.(*Error)
	assert.False(t, ok)
	assert.True(t, strings.Contains(err.Error(), "couldn't deserialize JSON"))
}

func TestFormatURLPath(t *testing.T) {
	assert.Equal(t, "/v1/resources/1/subresources/2",
		FormatURLPath("/v1/resources/%s/subresources/%s", "1", "2"))

	// Tests that each parameter is escaped for use in URLs
	assert.Equal(t, "/v1/resources/%25",
		FormatURLPath("/v1/resources/%s", "%"))
}

func TestGetBackendWithConfig(t *testing.T) {
	// No config overrides: https://github.com/stripe/stripe-go/issues/1894
	{
		config := &BackendConfig{}
		_ = GetBackendWithConfig(
			APIBackend,
			config,
		).(*BackendImplementation)

		// Config properties left unchanged
		assert.Nil(t, config.EnableTelemetry)
		assert.Nil(t, config.HTTPClient)
		assert.Nil(t, config.LeveledLogger)
		assert.Nil(t, config.MaxNetworkRetries)
		assert.Nil(t, config.URL)
	}
}

func TestGetBackendWithConfig_Loggers(t *testing.T) {
	leveledLogger := &LeveledLogger{}

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger: leveledLogger,
		},
	).(*BackendImplementation)

	assert.Equal(t, leveledLogger, backend.LeveledLogger)
}

func TestGetBackendWithConfig_TrimV1Suffix(t *testing.T) {
	{
		backend := GetBackendWithConfig(
			APIBackend,
			&BackendConfig{
				URL: String("https://api.com/v1"),
			},
		).(*BackendImplementation)

		// The `/v1` suffix has been stripped.
		assert.Equal(t, "https://api.com", backend.URL)
	}

	// Also support trimming a `/v1/` with an extra trailing slash which is
	// probably an often seen mistake.
	{
		backend := GetBackendWithConfig(
			APIBackend,
			&BackendConfig{
				URL: String("https://api.com/v1/"),
			},
		).(*BackendImplementation)

		assert.Equal(t, "https://api.com", backend.URL)
	}

	// No-op otherwise.
	{
		backend := GetBackendWithConfig(
			APIBackend,
			&BackendConfig{
				URL: String("https://api.com"),
			},
		).(*BackendImplementation)

		assert.Equal(t, "https://api.com", backend.URL)
	}
}

func TestParseID(t *testing.T) {
	// JSON string
	{
		id, ok := ParseID([]byte(`"ch_123"`))
		assert.Equal(t, "ch_123", id)
		assert.True(t, ok)
	}

	// JSON object
	{
		id, ok := ParseID([]byte(`{"id":"ch_123"}`))
		assert.Equal(t, "", id)
		assert.False(t, ok)
	}

	// Other JSON scalar (this should never be used, but check the results anyway)
	{
		id, ok := ParseID([]byte(`123`))
		assert.Equal(t, "", id)
		assert.False(t, ok)
	}

	// Edge case that should never happen; found via fuzzing
	{
		id, ok := ParseID([]byte(`"`))
		assert.Equal(t, "", id)
		assert.False(t, ok)
	}
}

// TestMultipleAPICalls will fail the test run if a race condition is thrown while running multiple NewRequest calls.
func TestMultipleAPICalls(t *testing.T) {
	wg := &sync.WaitGroup{}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := GetBackend(APIBackend).(*BackendImplementation)
			key := "apiKey"

			req, err := c.NewRequest("", "/v1/hello", key, "", nil)
			assert.NoError(t, err)

			assert.Equal(t, "Bearer "+key, req.Header.Get("Authorization"))
		}()
	}
	wg.Wait()
}

func TestIdempotencyKey(t *testing.T) {
	c := GetBackend(APIBackend).(*BackendImplementation)
	p := &Params{IdempotencyKey: String("idempotency-key")}

	req, err := c.NewRequest("", "/v1/hello", "", "", p)
	assert.NoError(t, err)

	assert.Equal(t, "idempotency-key", req.Header.Get("Idempotency-Key"))
}

func TestIdempotencyKey_GeneratedForWriteWithoutParams(t *testing.T) {
	c := GetBackend(APIBackend).(*BackendImplementation)

	req, err := c.NewRequest(http.MethodPost, "/v1/hello", "", "", nil)
	assert.NoError(t, err)
	assert.NotEmpty(t, req.Header.Get("Idempotency-Key"))

	req, err = c.NewRequest(http.MethodGet, "/v1/hello", "", "", nil)
	assert.NoError(t, err)
	assert.Empty(t, req.Header.Get("Idempotency-Key"))
}

func TestRawRequest_RetriesReuseIdempotencyKeyWithoutParams(t *testing.T) {
	var keys []string
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		if len(keys) < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			_, err := w.Write([]byte(`{"error":{"type":"api_error"}}`))
			assert.NoError(t, err)
			return
		}
		_, err := w.Write([]byte(`{"id":"ch_123","object":"charge"}`))
		assert.NoError(t, err)
	}))
	defer testServer.Close()

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     nullLeveledLogger,
			MaxNetworkRetries: Int64(2),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)
	backend.SetNetworkRetriesSleep(false)

	_, err := backend.RawRequest(http.MethodPost, "/v1/charges", "sk_test_123", "amount=100&currency=usd", nil)
	assert.NoError(t, err)

	assert.Len(t, keys, 3)
	assert.NotEmpty(t, keys[0])
	assert.Equal(t, keys[0], keys[1])
	assert.Equal(t, keys[0], keys[2])
}

func TestNewBackends(t *testing.T) {
	httpClient := &http.Client{}
	backends := NewBackends(httpClient)
	assert.Equal(t, httpClient, backends.API.(*BackendImplementation).HTTPClient)
	assert.Equal(t, httpClient, backends.Uploads.(*BackendImplementation).HTTPClient)
}

func TestStripeAccount(t *testing.T) {
	c := GetBackend(APIBackend).(*BackendImplementation)
	p := &Params{}
	p.SetStripeAccount("acct_123")

	req, err := c.NewRequest("", "/v1/hello", "", "", p)
	assert.NoError(t, err)

	assert.Equal(t, "acct_123", req.Header.Get("Stripe-Account"))
}

func TestExtractParamsWithoutMetadataField(t *testing.T) {
	type searchParams struct {
		SearchParams `form:"*"`
		Sort         string `form:"sort" json:"sort"`
	}

	formValues, commonParams, err := extractParams(&searchParams{
		SearchParams: SearchParams{Query: "status:'active'"},
		Sort:         "-created",
	})

	assert.NoError(t, err)
	assert.NotNil(t, formValues)
	assert.NotNil(t, commonParams)
}

func TestErrorOnDuplicateMetadata(t *testing.T) {
	c := GetBackend(APIBackend).(*BackendImplementation)
	type myParams struct {
		Params   `form:"*"`
		Metadata map[string]string `form:"metadata"`
	}

	metadata := map[string]string{"foo": "bar"}
	resource := APIResource{}
	err := c.Call("POST", "/v1/customers", "sk_test_xyz", &myParams{}, &resource)
	assert.NoError(t, err)

	err =
		c.Call("POST", "/v1/customers", "sk_test_xyz", &myParams{Metadata: metadata}, &resource)
	assert.NoError(t, err)

	err =
		c.Call("POST", "/v1/customers", "sk_test_xyz", &myParams{Params: Params{Metadata: metadata}}, &resource)
	assert.NoError(t, err)

	err =
		c.Call("POST", "/v1/customers", "sk_test_xyz", &myParams{Metadata: metadata, Params: Params{Metadata: metadata}}, &resource)
	assert.Errorf(t, err, "You cannot specify both the (deprecated) .Params.Metadata and .Metadata in myParams")
}

func TestErrorOnDuplicateExpand(t *testing.T) {
	c := GetBackend(APIBackend).(*BackendImplementation)
	type myParams struct {
		Params `form:"*"`
		Expand []*string `form:"expand"`
	}

	expand := []*string{String("foo"), String("bar")}
	resource := APIResource{}
	err := c.Call("POST", "/v1/customers", "sk_test_xyz", &myParams{}, &resource)
	assert.NoError(t, err)

	err =
		c.Call("POST", "/v1/customers", "sk_test_xyz", &myParams{Expand: expand}, &resource)
	assert.NoError(t, err)

	err =
		c.Call("POST", "/v1/customers", "sk_test_xyz", &myParams{
			Params: Params{Expand: expand},
		}, &resource)
	assert.NoError(t, err)

	err =
		c.Call("POST", "/v1/customers", "sk_test_xyz", &myParams{
			Expand: expand, Params: Params{Expand: expand}}, &resource)

	assert.Errorf(t, err, "You cannot specify both the (deprecated) .Params.Expand and .Expand in myParams")
}

func TestUnmarshalJSONVerbose(t *testing.T) {
	type testServerResponse struct {
		Message string `json:"message"`
	}

	backend := GetBackend(APIBackend).(*BackendImplementation)

	// Valid JSON
	{
		type testServerResponse struct {
			Message string `json:"message"`
		}

		var sample testServerResponse
		err := backend.unmarshalJSONVerbose(context.Background(), 200, []byte(`{"message":"hello"}`), &sample)
		assert.NoError(t, err)
		assert.Equal(t, "hello", sample.Message)
	}

	// Invalid JSON (short)
	{
		body := `server error`

		var sample testServerResponse
		err := backend.unmarshalJSONVerbose(context.Background(), 200, []byte(body), &sample)
		assert.Regexp(t,
			fmt.Sprintf(`^couldn't deserialize JSON \(response status: 200, body sample: '%s'\): invalid character`, body),
			err)
	}

	// Invalid JSON (long, and therefore truncated)
	{
		// Assembles a body that's at least as long as our maximum sample.
		// body is ~130 characters * 5.
		bodyText := `this is a really long body that will be truncated when added to the error message to protect against dumping huge responses in logs `
		body := bodyText + bodyText + bodyText + bodyText + bodyText

		var sample testServerResponse
		err := backend.unmarshalJSONVerbose(context.Background(), 200, []byte(body), &sample)
		assert.Regexp(t,
			fmt.Sprintf(`^couldn't deserialize JSON \(response status: 200, body sample: '%s ...'\): invalid character`, body[0:500]),
			err)
	}
}

func TestUserAgent(t *testing.T) {
	c := GetBackend(APIBackend).(*BackendImplementation)

	req, err := c.NewRequest("", "/v1/hello", "", "", nil)
	assert.NoError(t, err)

	// We keep out version constant private to the package, so use a regexp
	// match instead.
	expectedPattern := regexp.MustCompile(`^Stripe/v1 GoBindings/[.\-\w\d]+( AIAgent/\w+)?$`)

	match := expectedPattern.MatchString(req.Header.Get("User-Agent"))
	assert.True(t, match)
}

func TestUserAgentWithAppInfo(t *testing.T) {
	appInfo := &AppInfo{
		Name:      "MyAwesomePlugin",
		PartnerID: "partner_1234",
		URL:       "https://myawesomeplugin.info",
		Version:   "1.2.34",
	}
	SetAppInfo(appInfo)
	defer SetAppInfo(nil)

	c := GetBackend(APIBackend).(*BackendImplementation)

	req, err := c.NewRequest("", "/v1/hello", "", "", nil)
	assert.NoError(t, err)

	//
	// User-Agent
	//

	// We keep out version constant private to the package, so use a regexp
	// match instead.
	expectedPattern := regexp.MustCompile(`^Stripe/v1 GoBindings/[.\-\w\d]+ MyAwesomePlugin/1.2.34 \(https://myawesomeplugin.info\)( AIAgent/\w+)?$`)

	match := expectedPattern.MatchString(req.Header.Get("User-Agent"))
	assert.True(t, match)

	//
	// X-Stripe-Client-User-Agent
	//

	encodedUserAgent := req.Header.Get("X-Stripe-Client-User-Agent")
	assert.NotEmpty(t, encodedUserAgent)

	var userAgent map[string]interface{}
	err = json.Unmarshal([]byte(encodedUserAgent), &userAgent)
	assert.NoError(t, err)

	application := userAgent["application"].(map[string]interface{})

	assert.Equal(t, "MyAwesomePlugin", application["name"])
	assert.Equal(t, "partner_1234", application["partner_id"])
	assert.Equal(t, "https://myawesomeplugin.info", application["url"])
	assert.Equal(t, "1.2.34", application["version"])
}

func TestStripeClientUserAgent(t *testing.T) {
	c := GetBackend(APIBackend).(*BackendImplementation)

	req, err := c.NewRequest("", "/v1/hello", "", "", nil)
	assert.NoError(t, err)

	encodedUserAgent := req.Header.Get("X-Stripe-Client-User-Agent")
	assert.NotEmpty(t, encodedUserAgent)

	var userAgent map[string]string
	err = json.Unmarshal([]byte(encodedUserAgent), &userAgent)
	assert.NoError(t, err)

	//
	// Just test a few headers that we know to be stable.
	//

	assert.Empty(t, userAgent["application"])
	assert.Equal(t, "go", userAgent["lang"])
	assert.Equal(t, runtime.Version(), userAgent["lang_version"])

	// platform should be present when telemetry is enabled
	expectedPlatform := runtime.GOOS + " " + runtime.GOARCH
	assert.Equal(t, expectedPlatform, userAgent["platform"])
}

func TestStripeClientUserAgentTelemetryIsolation(t *testing.T) {
	for _, firstEnabled := range []bool{true, false} {
		t.Run(fmt.Sprintf("first_enabled_%t", firstEnabled), func(t *testing.T) {
			resetTelemetryID()
			configDirOverride = t.TempDir()
			initUserAgent()
			t.Cleanup(func() {
				resetTelemetryID()
				initUserAgent()
			})

			const seededID = "aabbccddeeff00112233445566778899"
			assert.NoError(t, os.WriteFile(filepath.Join(configDirOverride, "telemetry_id"), []byte(seededID), 0600))
			enabled := GetBackendWithConfig(APIBackend, &BackendConfig{EnableTelemetry: Bool(true)}).(*BackendImplementation)
			disabled := GetBackendWithConfig(APIBackend, &BackendConfig{EnableTelemetry: Bool(false)}).(*BackendImplementation)
			var firstHeader string
			for i, enableTelemetry := range []bool{firstEnabled, !firstEnabled, firstEnabled} {
				backend := disabled
				if enableTelemetry {
					backend = enabled
				}
				req, err := backend.NewRequest(http.MethodGet, "/v1/hello", "", "", nil)
				assert.NoError(t, err)
				encoded := req.Header.Get("X-Stripe-Client-User-Agent")
				switch i {
				case 0:
					firstHeader = encoded
				case 2:
					assert.Equal(t, firstHeader, encoded)
				}
				var userAgent map[string]string
				assert.NoError(t, json.Unmarshal([]byte(encoded), &userAgent))
				assert.Equal(t, "go", userAgent["lang"])
				assert.Equal(t, runtime.Version(), userAgent["lang_version"])
				if enableTelemetry {
					assert.Equal(t, seededID, userAgent["telemetry_id"])
					assert.Equal(t, runtime.GOOS+" "+runtime.GOARCH, userAgent["platform"])
				} else {
					assert.NotContains(t, userAgent, "telemetry_id")
					assert.NotContains(t, userAgent, "platform")
				}
			}
		})
	}
}

func TestStripeClientUserAgentConcurrentTelemetryIsolation(t *testing.T) {
	resetTelemetryID()
	configDirOverride = t.TempDir()
	initUserAgent()
	t.Cleanup(func() {
		resetTelemetryID()
		initUserAgent()
	})

	const seededID = "aabbccddeeff00112233445566778899"
	assert.NoError(t, os.WriteFile(filepath.Join(configDirOverride, "telemetry_id"), []byte(seededID), 0600))
	enabled := GetBackendWithConfig(APIBackend, &BackendConfig{EnableTelemetry: Bool(true)}).(*BackendImplementation)
	disabled := GetBackendWithConfig(APIBackend, &BackendConfig{EnableTelemetry: Bool(false)}).(*BackendImplementation)

	const workers = 32
	requests := make([]*http.Request, workers)
	errors := make([]error, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			backend := disabled
			if i%2 == 0 {
				backend = enabled
			}
			<-start
			requests[i], errors[i] = backend.NewRequest(http.MethodGet, "/v1/hello", "", "", nil)
		}(i)
	}
	close(start)
	wg.Wait()

	for i, req := range requests {
		assert.NoError(t, errors[i])
		var userAgent map[string]string
		assert.NoError(t, json.Unmarshal([]byte(req.Header.Get("X-Stripe-Client-User-Agent")), &userAgent))
		assert.Equal(t, "go", userAgent["lang"])
		assert.Equal(t, runtime.Version(), userAgent["lang_version"])
		if i%2 == 0 {
			assert.Equal(t, seededID, userAgent["telemetry_id"])
			assert.Equal(t, runtime.GOOS+" "+runtime.GOARCH, userAgent["platform"])
		} else {
			assert.NotContains(t, userAgent, "telemetry_id")
			assert.NotContains(t, userAgent, "platform")
		}
	}
}

func TestStripeClientUserAgentWithAppInfo(t *testing.T) {
	originalAppInfo := appInfo
	resetTelemetryID()
	configDirOverride = t.TempDir()
	t.Cleanup(func() {
		resetTelemetryID()
		SetAppInfo(originalAppInfo)
	})

	enabled := GetBackendWithConfig(APIBackend, &BackendConfig{EnableTelemetry: Bool(true)}).(*BackendImplementation)
	disabled := GetBackendWithConfig(APIBackend, &BackendConfig{EnableTelemetry: Bool(false)}).(*BackendImplementation)
	for _, info := range []*AppInfo{
		{Name: "ExamplePlugin", URL: "https://example.com/plugin", Version: "1.2.34"},
		{Name: "ReplacementPlugin", URL: "https://example.com/replacement", Version: "2.0.0"},
	} {
		SetAppInfo(info)
		for _, backend := range []*BackendImplementation{enabled, disabled} {
			req, err := backend.NewRequest("", "/v1/hello", "", "", nil)
			assert.NoError(t, err)

			encoded := req.Header.Get("X-Stripe-Client-User-Agent")
			assert.NotEmpty(t, encoded)
			var userAgent map[string]interface{}
			assert.NoError(t, json.Unmarshal([]byte(encoded), &userAgent))

			decodedAppInfo := userAgent["application"].(map[string]interface{})
			assert.Equal(t, info.Name, decodedAppInfo["name"])
			assert.Equal(t, info.URL, decodedAppInfo["url"])
			assert.Equal(t, info.Version, decodedAppInfo["version"])
			if backend.enableTelemetry {
				assert.Equal(t, telemetryIDValue, userAgent["telemetry_id"])
				assert.NotEmpty(t, userAgent["telemetry_id"])
				assert.Equal(t, runtime.GOOS+" "+runtime.GOARCH, userAgent["platform"])
			} else {
				assert.NotContains(t, userAgent, "telemetry_id")
				assert.NotContains(t, userAgent, "platform")
			}
		}
	}
}

func TestDetectAIAgent(t *testing.T) {
	// Test detection of a specific agent
	t.Run("DetectsAgent", func(t *testing.T) {
		getEnv := func(key string) (string, bool) {
			if key == "CLAUDECODE" {
				return "1", true
			}
			return "", false
		}
		agent, ok := detectAIAgent(getEnv)
		assert.True(t, ok)
		assert.Equal(t, "claude_code", agent)
	})

	// Test no agent detected
	t.Run("NoAgent", func(t *testing.T) {
		getEnv := func(key string) (string, bool) { return "", false }
		agent, ok := detectAIAgent(getEnv)
		assert.False(t, ok)
		assert.Equal(t, "", agent)
	})

	// Test each agent individually
	t.Run("AllAgents", func(t *testing.T) {
		for k, expected := range aiAgents {
			getEnv := func(key string) (string, bool) {
				if key == k {
					return "1", true
				}
				return "", false
			}
			agent, ok := detectAIAgent(getEnv)
			assert.True(t, ok)
			assert.Equal(t, expected, agent, "Expected %s for env var %s", expected, k)
		}
	})
}

func TestUserAgentWithAIAgent(t *testing.T) {
	// Save and restore the original encodedUserAgent
	originalEncodedUserAgent := encodedUserAgent
	defer func() {
		encodedUserAgent = originalEncodedUserAgent
	}()

	// Simulate AI agent detection by manually setting the user agent
	encodedUserAgent = "Stripe/v1 GoBindings/" + clientversion + " AIAgent/claude_code"

	c := GetBackend(APIBackend).(*BackendImplementation)
	req, err := c.NewRequest("", "/v1/hello", "", "", nil)
	assert.NoError(t, err)

	assert.Contains(t, req.Header.Get("User-Agent"), "AIAgent/claude_code")
}

func TestStripeClientUserAgentWithAIAgent(t *testing.T) {
	resetTelemetryID()
	configDirOverride = t.TempDir()
	initUserAgent()
	t.Cleanup(func() {
		resetTelemetryID()
		initUserAgent()
	})

	encoded := getEncodedStripeUserAgent(true)
	var userAgent map[string]interface{}
	err := json.Unmarshal([]byte(encoded), &userAgent)
	assert.NoError(t, err)

	// The ai_agent field may or may not be present depending on the test
	// environment. If no AI agent env var is set, the key should be absent
	// (omitempty). We just verify the JSON is valid and the field type is
	// correct if present.
	if val, ok := userAgent["ai_agent"]; ok {
		_, isString := val.(string)
		assert.True(t, isString)
	}
}

func TestStripeClientUserAgentContainsTelemetryID(t *testing.T) {
	resetTelemetryID()
	configDirOverride = t.TempDir()
	initUserAgent()
	t.Cleanup(func() {
		resetTelemetryID()
		initUserAgent()
	})

	encoded := getEncodedStripeUserAgent(true)
	var userAgent map[string]interface{}
	err := json.Unmarshal([]byte(encoded), &userAgent)
	assert.NoError(t, err)

	// telemetry_id should be present when telemetry is enabled. The value is a
	// 32-character hex string (16 random bytes encoded as hex). We validate format
	// rather than exact value because it is generated at runtime.
	telemetryID, ok := userAgent["telemetry_id"]
	assert.True(t, ok, "expected 'telemetry_id' field to be present in X-Stripe-Client-User-Agent when telemetry is enabled")
	telemetryIDStr, isString := telemetryID.(string)
	assert.True(t, isString, "expected 'telemetry_id' field to be a string")
	assert.Regexp(t, `^[0-9a-f]{32}$`, telemetryIDStr, "expected 'telemetry_id' to be a 32-char lowercase hex string")
}

func TestStripeClientUserAgentOmitsTelemetryIDAndPlatformWhenDisabled(t *testing.T) {
	resetTelemetryID()
	configDirOverride = t.TempDir()
	initUserAgent()
	t.Cleanup(func() {
		resetTelemetryID()
		initUserAgent()
	})

	encoded := getEncodedStripeUserAgent(false)
	var userAgent map[string]interface{}
	err := json.Unmarshal([]byte(encoded), &userAgent)
	assert.NoError(t, err)

	assert.NotContains(t, userAgent, "telemetry_id")
	assert.NotContains(t, userAgent, "platform")
	assert.Empty(t, telemetryIDValue)
	_, err = os.Stat(filepath.Join(configDirOverride, "telemetry_id"))
	assert.True(t, os.IsNotExist(err), "disabled telemetry must not create an ID file")
}

func TestResponseToError(t *testing.T) {
	c := GetBackend(APIBackend).(*BackendImplementation)

	// A test response that includes a status code and request ID.
	res := &http.Response{
		Header: http.Header{
			"Request-Id": []string{"request-id"},
		},
		StatusCode: 402,
	}

	// An error that contains expected fields which we're going to serialize to
	// JSON and inject into our conversion function.
	expectedErr := &Error{
		Code:  ErrorCodeMissing,
		Msg:   "That card was declined",
		Param: "expiry_date",
		Type:  ErrorTypeCard,
	}
	bytes, err := json.Marshal(expectedErr)
	assert.NoError(t, err)

	// Unpack the error that we just serialized so that we can inject a
	// type-specific field into it ("decline_code"). This will show up in a
	// field on a special CardError type which is attached to the common
	// Error.
	var raw map[string]string
	err = json.Unmarshal(bytes, &raw)
	assert.NoError(t, err)

	expectedDeclineCode := DeclineCodeInvalidCVC
	raw["decline_code"] = string(expectedDeclineCode)
	bytes, err = json.Marshal(raw)
	assert.NoError(t, err)

	// A generic Golang error.
	err = c.ResponseToError(res, wrapError(bytes))

	// An error containing Stripe-specific fields that we cast back from the
	// generic Golang error.
	stripeErr := err.(*Error)

	assert.Equal(t, expectedErr.Code, stripeErr.Code)
	assert.Equal(t, expectedErr.Msg, stripeErr.Msg)
	assert.Equal(t, expectedErr.Param, stripeErr.Param)
	assert.Equal(t, res.Header.Get("Request-Id"), stripeErr.RequestID)
	assert.Equal(t, res.StatusCode, stripeErr.HTTPStatusCode)
	assert.Equal(t, expectedErr.Type, stripeErr.Type)
	assert.Equal(t, expectedDeclineCode, stripeErr.DeclineCode)

	// Not exhaustive, but verify LastResponse is basically working as
	// expected.
	assert.Equal(t, res.Header.Get("Request-Id"), stripeErr.LastResponse.RequestID)
	assert.Equal(t, res.StatusCode, stripeErr.LastResponse.StatusCode)

	// Just a bogus type coercion to demonstrate how this code might be
	// written. Because we've assigned ErrorTypeCard as the error's type, Err
	// should always come out as a CardError.
	_, ok := stripeErr.Err.(*InvalidRequestError)
	assert.False(t, ok)

	cardErr, ok := stripeErr.Err.(*CardError)
	assert.True(t, ok)

	// For backwards compatibility, `DeclineCode` is also set on the
	// `CardError` structure.
	assert.Equal(t, expectedDeclineCode, cardErr.DeclineCode)
}

func TestStringSlice(t *testing.T) {
	input := []string{"a", "b", "c"}
	result := StringSlice(input)

	assert.Equal(t, "a", *result[0])
	assert.Equal(t, "b", *result[1])
	assert.Equal(t, "c", *result[2])

	assert.Equal(t, 0, len(StringSlice(nil)))
}

func TestInt64Slice(t *testing.T) {
	input := []int64{8, 7, 6}
	result := Int64Slice(input)

	assert.Equal(t, int64(8), *result[0])
	assert.Equal(t, int64(7), *result[1])
	assert.Equal(t, int64(6), *result[2])

	assert.Equal(t, 0, len(Int64Slice(nil)))
}

func TestFloat64Slice(t *testing.T) {
	input := []float64{8, 7, 6}
	result := Float64Slice(input)

	assert.Equal(t, float64(8), *result[0])
	assert.Equal(t, float64(7), *result[1])
	assert.Equal(t, float64(6), *result[2])

	assert.Equal(t, 0, len(Float64Slice(nil)))
}

func TestBoolSlice(t *testing.T) {
	input := []bool{true, false, true, false}
	result := BoolSlice(input)

	assert.Equal(t, true, *result[0])
	assert.Equal(t, false, *result[1])
	assert.Equal(t, true, *result[2])
	assert.Equal(t, false, *result[3])

	assert.Equal(t, 0, len(BoolSlice(nil)))
}

func TestTimeValue_NilPointer(t *testing.T) {
	var nilTime *time.Time
	result := TimeValue(nilTime)
	assert.Equal(t, time.Time{}, result)
}

func TestTime(t *testing.T) {
	now := time.Now()
	stripeNow := Time(now)
	assert.Equal(t, &now, stripeNow)
	result := TimeValue(stripeNow)
	assert.Equal(t, now, result)
}

func TestString(t *testing.T) {
	input := "foo"
	result := String(input)
	assert.Equal(t, "foo", *result)
}

func TestString_Enum(t *testing.T) {
	type MyEnum string
	const (
		MyEnumFoo MyEnum = "foo"
		MyEnumBar MyEnum = "bar"
	)

	assert.Equal(t, "foo", *String(MyEnumFoo))
	assert.Equal(t, "foo", *String(string(MyEnumFoo)))
}

func TestRawRequestPreviewPost(t *testing.T) {
	var body string
	var path string
	var method string
	var contentType string
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, _ := io.ReadAll(r.Body)
		assert.NoError(t, r.Body.Close())
		body = string(req)
		path = r.URL.RequestURI()
		method = r.Method
		contentType = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{"object": "abc", "xyz": {"def": "jih"}}`))
		assert.NoError(t, err)
	}))

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	type MyXYZ struct {
		DEF string `json:"def"`
	}
	type MyABC struct {
		Object string `json:"object"`
		XYZ    MyXYZ  `json:"xyz"`
	}
	params := &RawParams{Params: Params{}}
	response, err := backend.RawRequest(http.MethodPost, "/v2/abcs", "sk_test_xyz", `{"foo":"myFoo","bar":{"baz":false}}`, params)
	assert.NoError(t, err)
	myABC := &MyABC{}
	assert.Nil(t, params.Headers)
	assert.Equal(t, `{"foo":"myFoo","bar":{"baz":false}}`, body)
	assert.Equal(t, `/v2/abcs`, path)
	assert.Equal(t, `POST`, method)
	assert.Equal(t, `application/json`, contentType)
	// assert.Equal(t, previewVersion, stripeVersion)
	err = json.Unmarshal(response.RawJSON, myABC)
	assert.NoError(t, err)
	assert.Equal(t, "jih", myABC.XYZ.DEF)
	assert.Equal(t, "abc", myABC.Object)
	defer testServer.Close()
}

func TestRawRequestStandardGet(t *testing.T) {
	var body string
	var path string
	var method string
	var contentType string
	var stripeVersion string
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, _ := io.ReadAll(r.Body)
		assert.NoError(t, r.Body.Close())
		body = string(req)
		path = r.URL.RequestURI()
		method = r.Method
		contentType = r.Header.Get("Content-Type")
		stripeVersion = r.Header.Get("Stripe-Version")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{"object": "abc", "xyz": {"def": "jih"}}`))
		assert.NoError(t, err)
	}))

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	_, err := backend.RawRequest(http.MethodGet, "/v1/abc?foo=myFoo", "sk_test_xyz", ``, nil)
	assert.NoError(t, err)
	assert.Equal(t, ``, body)
	assert.Equal(t, `/v1/abc?foo=myFoo`, path)
	assert.Equal(t, `GET`, method)
	assert.Equal(t, `application/x-www-form-urlencoded`, contentType)
	assert.Equal(t, APIVersion, stripeVersion)
	assert.NoError(t, err)
	defer testServer.Close()
}

func TestRawRequestStandardPost(t *testing.T) {
	var body string
	var path string
	var method string
	var contentType string
	var stripeVersion string
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, _ := io.ReadAll(r.Body)
		assert.NoError(t, r.Body.Close())
		body = string(req)
		path = r.URL.RequestURI()
		method = r.Method
		contentType = r.Header.Get("Content-Type")
		stripeVersion = r.Header.Get("Stripe-Version")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{"object": "abc", "xyz": {"def": "jih"}}`))
		assert.NoError(t, err)
	}))

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	_, err := backend.RawRequest(http.MethodPost, "/v1/abc", "sk_test_xyz", `foo=myFoo`, nil)
	assert.NoError(t, err)
	assert.Equal(t, `foo=myFoo`, body)
	assert.Equal(t, `/v1/abc`, path)
	assert.Equal(t, `POST`, method)
	assert.Equal(t, `application/x-www-form-urlencoded`, contentType)
	assert.Equal(t, APIVersion, stripeVersion)
	assert.NoError(t, err)
	defer testServer.Close()
}

func TestRawRequestPreviewGet(t *testing.T) {
	var body string
	var path string
	var method string
	var contentType string
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, _ := io.ReadAll(r.Body)
		assert.NoError(t, r.Body.Close())
		body = string(req)
		path = r.URL.RequestURI()
		method = r.Method
		contentType = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{"object": "abc", "xyz": {"def": "jih"}}`))
		assert.NoError(t, err)
	}))

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	params := &RawParams{Params: Params{}}
	_, err := backend.RawRequest(http.MethodGet, "/v2/abc?foo=myFoo", "sk_test_xyz", ``, params)
	assert.NoError(t, err)
	assert.Equal(t, ``, body)
	assert.Equal(t, `/v2/abc?foo=myFoo`, path)
	assert.Equal(t, `GET`, method)
	assert.Equal(t, `application/json`, contentType)
	// assert.Equal(t, previewVersion, stripeVersion)
	assert.NoError(t, err)
	defer testServer.Close()
}

func TestRawRequestWithAdditionalHeaders(t *testing.T) {
	var body string
	var path string
	var method string
	var contentType string
	var fooHeader string
	var stripeContext string
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, _ := io.ReadAll(r.Body)
		assert.NoError(t, r.Body.Close())
		body = string(req)
		path = r.URL.RequestURI()
		method = r.Method
		contentType = r.Header.Get("Content-Type")
		fooHeader = r.Header.Get("foo")
		stripeContext = r.Header.Get("Stripe-Context")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{"object": "abc", "xyz": {"def": "jih"}}`))
		assert.NoError(t, err)
	}))

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	).(*BackendImplementation)

	headers := http.Header{}
	headers.Set("foo", "bar")
	params := &RawParams{Params: Params{Headers: headers}, StripeContext: "acct_123"}

	_, err := backend.RawRequest(http.MethodPost, "/v2/abc", "sk_test_xyz", `{"foo":"myFoo"}`, params)
	assert.NoError(t, err)
	assert.Equal(t, `{"foo":"myFoo"}`, body)
	assert.Equal(t, `/v2/abc`, path)
	assert.Equal(t, `POST`, method)
	assert.Equal(t, `application/json`, contentType)
	assert.Equal(t, `bar`, fooHeader)
	assert.Equal(t, `acct_123`, stripeContext)
	assert.NoError(t, err)
	defer testServer.Close()
}

func TestRawRequestTelemetry(t *testing.T) {
	var telemetry []byte
	i := 0
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.NoError(t, r.Body.Close())
		telemetry = []byte(r.Header.Get("X-Stripe-Client-Telemetry"))
		i += 1
		w.Header().Add("Request-Id", fmt.Sprintf("req_%d", i))
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{"object": "abc", "xyz": {"def": "jih"}}`))
		assert.NoError(t, err)
	}))

	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
			EnableTelemetry:   Bool(true),
		},
	).(*BackendImplementation)

	params := &RawParams{Params: Params{}}
	_, err := backend.RawRequest(http.MethodPost, "/v2/abcs", "sk_test_xyz", `{}`, params)
	assert.Empty(t, telemetry)
	assert.NoError(t, err)
	// Again, for the telemetry.
	_, err = backend.RawRequest(http.MethodPost, "/v2/abcs", "sk_test_xyz", `{}`, params)
	assert.NoError(t, err)
	metrics := struct {
		LastRequestMetrics requestMetrics `json:"last_request_metrics"`
	}{}
	assert.NoError(t, json.Unmarshal(telemetry, &metrics))
	assert.Equal(t, []string{"raw_request"}, metrics.LastRequestMetrics.Usage)
	defer testServer.Close()
}

//
// ---
//

// A simple function that allows us to represent an error response from Stripe
// which comes wrapper in a JSON object with a single field of "error".
func wrapError(serialized []byte) []byte {
	return []byte(`{"error":` + string(serialized) + `}`)
}

func TestStripeContextWhenUnset(t *testing.T) {
	c := GetBackend(APIBackend).(*BackendImplementation)
	req, err := c.NewRequest("", "/v2/foo", "", "", nil)
	assert.NoError(t, err)
	assert.Empty(t, req.Header.Get("Stripe-Context"))
}

func TestStripeContextWhenSetWithV1(t *testing.T) {
	c := GetBackend(APIBackend).(*BackendImplementation)
	req, err := c.NewRequest("", "/v1/foo", "", "", nil)
	assert.NoError(t, err)
	assert.Empty(t, req.Header.Get("Stripe-Context"))
}

func TestStripeContextWhenSet(t *testing.T) {
	c := GetBackendWithConfig(APIBackend, &BackendConfig{StripeContext: ParseStripeContext("ctx").StringPtr()}).(*BackendImplementation)
	req, err := c.NewRequest("", "/v2/foo", "", "", nil)
	assert.NoError(t, err)
	assert.Equal(t, "ctx", req.Header.Get("Stripe-Context"))
}

func TestStripeContextWhenSetInParams(t *testing.T) {
	c := GetBackendWithConfig(APIBackend, &BackendConfig{StripeContext: String("ctx")}).(*BackendImplementation)
	req, err := c.NewRequest("", "/v2/foo", "", "", &Params{StripeContext: String("requestCtx")})
	assert.NoError(t, err)
	assert.Equal(t, "requestCtx", req.Header.Get("Stripe-Context"))
}

func TestStripeContextPrecedence(t *testing.T) {
	// Test precedence: BackendConfig.StripeContext vs Params.StripeContext

	// Case 1: Only BackendConfig.StripeContext is set
	{
		c := GetBackendWithConfig(APIBackend, &BackendConfig{StripeContext: String("ctx")}).(*BackendImplementation)
		req, err := c.NewRequest("", "/v2/foo", "", "", nil)
		assert.NoError(t, err)
		assert.Equal(t, "ctx", req.Header.Get("Stripe-Context"))
	}

	// Case 2: Only Params.StripeContext is set
	{
		c := GetBackendWithConfig(APIBackend, &BackendConfig{}).(*BackendImplementation)
		req, err := c.NewRequest("", "/v2/foo", "", "", &Params{StripeContext: String("requestCtx")})
		assert.NoError(t, err)
		assert.Equal(t, "requestCtx", req.Header.Get("Stripe-Context"))
	}

	// Case 3: Neither is set
	{
		c := GetBackendWithConfig(APIBackend, &BackendConfig{}).(*BackendImplementation)
		req, err := c.NewRequest("", "/v2/foo", "", "", nil)
		assert.NoError(t, err)
		assert.Empty(t, req.Header.Get("Stripe-Context"))
	}

	// Case 4: Both are set, Params.StripeContext should take precedence
	{
		c := GetBackendWithConfig(APIBackend, &BackendConfig{StripeContext: String("ctx")}).(*BackendImplementation)
		req, err := c.NewRequest("", "/v2/foo", "", "", &Params{StripeContext: String("requestCtx")})
		assert.NoError(t, err)
		assert.Equal(t, "requestCtx", req.Header.Get("Stripe-Context"))
	}

	// Case 5: Setting an empty StripeContext on the request should overwrite and clear the header
	{
		c := GetBackendWithConfig(APIBackend, &BackendConfig{StripeContext: String("ctx")}).(*BackendImplementation)
		ctx := NewStripeContext(nil)
		req, err := c.NewRequest("", "/v2/foo", "", "", &Params{StripeContext: ctx.StringPtr()})
		assert.NoError(t, err)
		assert.Empty(t, req.Header.Get("Stripe-Context"))
	}
}

func TestHandleV2ErrorWhenKnownError(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		_, err := w.Write([]byte(`{"error":{"type":"temporary_session_expired","message":"Temporary session expired"}}`))
		assert.NoError(t, err)
	}))
	defer testServer.Close()
	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			EnableTelemetry:   Bool(true),
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	)
	err := backend.Call(http.MethodGet, "/v2/hello", "sk_test_xyz", &Params{}, &APIResource{})
	assert.Error(t, err)
	stripeErr, ok := err.(*TemporarySessionExpiredError)
	assert.True(t, ok)
	assert.Equal(t, "Temporary session expired", stripeErr.Message)
}

func TestHandleV2ErrorWhenUnknownError(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Request-Id", "req_123")
		w.WriteHeader(400)
		_, err := w.Write([]byte(`{"error":{"type":"unknown_type","message":"Some message"}}`))
		assert.NoError(t, err)
	}))
	defer testServer.Close()
	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			EnableTelemetry:   Bool(true),
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	)
	err := backend.Call(http.MethodGet, "/v2/hello", "sk_test_xyz", &Params{}, &APIResource{})
	assert.Error(t, err)
	stripeErr, ok := err.(*V2RawError)
	assert.True(t, ok)
	assert.Equal(t, "Some message", stripeErr.Message)
	assert.Equal(t, "req_123", stripeErr.RequestID)
	assert.Equal(t, 400, stripeErr.HTTPStatusCode)
}

func TestHandleV2ErrorWhenUnknownErrorWithoutType(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Request-Id", "req_123")
		w.WriteHeader(400)
		_, err := w.Write([]byte(`{"error":{"message":"Some message"}}`))
		assert.NoError(t, err)
	}))
	defer testServer.Close()
	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			EnableTelemetry:   Bool(true),
			LeveledLogger:     debugLeveledLogger,
			MaxNetworkRetries: Int64(0),
			URL:               String(testServer.URL),
		},
	)
	err := backend.Call(http.MethodGet, "/v2/hello", "sk_test_xyz", &Params{}, &APIResource{})
	assert.Error(t, err)
	stripeErr, ok := err.(*V2RawError)
	assert.True(t, ok)
	assert.Equal(t, "Some message", stripeErr.Message)
	assert.Equal(t, "req_123", stripeErr.RequestID)
	assert.Equal(t, 400, stripeErr.HTTPStatusCode)
}

// TestHandleResponseBufferingErrors_NilResponse tests the segmentation fault
// described in https://github.com/stripe/stripe-go/issues/2211
// When http.Client.Do returns an error, the *http.Response may be nil.
// The handleResponseBufferingErrors method should handle this case without panicking.
func TestHandleResponseBufferingErrors_NilResponse(t *testing.T) {
	backend := GetBackendWithConfig(
		APIBackend,
		&BackendConfig{
			LeveledLogger:     nullLeveledLogger,
			MaxNetworkRetries: Int64(0),
		},
	).(*BackendImplementation)

	// Simulate a timeout error where http.Client.Do returns nil response
	var resp *http.Response = nil
	timeoutErr := fmt.Errorf("timeout error")

	_, err := backend.handleResponseBufferingErrors(resp, timeoutErr)
	assert.Error(t, err)
	assert.Equal(t, timeoutErr, err)
}

func BenchmarkCollectAllUnsetFields(b *testing.B) {
	// Minimal params — just the root struct with one unset field.
	b.Run("minimal", func(b *testing.B) {
		params := &PaymentIntentCreateParams{
			Amount:   Int64(1000),
			Currency: String("usd"),
		}
		params.AddUnsetField(PaymentIntentCreateParamsUnsetFieldMandateData)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			collectAllUnsetFields(reflect.ValueOf(params))
		}
	})

	// Deeply nested params — many populated sub-structs to stress the
	// recursive reflection walk.
	b.Run("deeply_nested", func(b *testing.B) {
		params := &PaymentIntentCreateParams{
			Amount:   Int64(1000),
			Currency: String("usd"),
			PaymentMethodOptions: &PaymentIntentCreatePaymentMethodOptionsParams{
				Card: &PaymentIntentCreatePaymentMethodOptionsCardParams{
					Installments: &PaymentIntentCreatePaymentMethodOptionsCardInstallmentsParams{
						Enabled: Bool(true),
					},
				},
				USBankAccount: &PaymentIntentCreatePaymentMethodOptionsUSBankAccountParams{
					FinancialConnections: &PaymentIntentCreatePaymentMethodOptionsUSBankAccountFinancialConnectionsParams{
						Permissions: []*string{String("payment_method")},
					},
				},
			},
			PaymentMethodData: &PaymentIntentCreatePaymentMethodDataParams{
				BillingDetails: &PaymentIntentCreatePaymentMethodDataBillingDetailsParams{
					Address: &AddressParams{
						City:    String("SF"),
						Country: String("US"),
					},
				},
			},
			Shipping: &ShippingDetailsParams{
				Address: &AddressParams{
					City:    String("SF"),
					Country: String("US"),
				},
				Name: String("Test"),
			},
		}
		params.AddUnsetField(PaymentIntentCreateParamsUnsetFieldMandateData)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			collectAllUnsetFields(reflect.ValueOf(params))
		}
	})
}

func TestAssertOriginRelativePath(t *testing.T) {
	originRelative := []string{
		"/v1/customers/cus_123",
		"/v1/customers",
		"/v2/core/accounts?page=page_123&limit=2",
		// "@" is legal inside a path or query string -- it only opens an
		// authority when it precedes the first "/".
		"/v1/customers?email=user%40example.com",
		"/v1/invoices/in_123@456",
		// A backslash does not open an authority: the "/" already closed it.
		`/v1/\evil.example`,
		// Dots are fine anywhere other than a whole "." or ".." segment.
		"/v1/reporting/report_types/balance.summary.1",
		"/v1/customers/...",
		"/v1/customers/.cus_123",
		"/v1/customers/cus_123..",
		"/v1/customers?email=a..b%40example.com",
		// A double-encoded dot reaches the API as the literal "%2E".
		"/v1/customers/%252E",
		// An encoded slash is fine as long as no piece around it is a dot segment.
		"/v1/coupons/summer%2F2017",
	}
	for _, path := range originRelative {
		assert.NoError(t, validatePath(path), "expected to accept %q", path)
	}

	hostile := []string{
		// Each of these moves the request's authority off api.stripe.com.
		"@evil.example/v1/leak",
		":pw@evil.example/v1/leak",
		":80@evil.example/v1/leak",
		// Extends the host into an attacker-owned subdomain
		// (api.stripe.com.evil.example), which has a valid certificate.
		".evil.example/v1/leak",
		"-evil.example/v1/leak",
		"https://evil.example/v1/leak",
		"//evil.example/v1/leak",
		"",
		"v1/customers",
	}
	for _, path := range hostile {
		assert.Error(t, validatePath(path), "expected to reject %q", path)
	}
}

func TestNewRequestRejectsHostilePath(t *testing.T) {
	c := GetBackend(APIBackend).(*BackendImplementation)

	req, err := c.NewRequest(http.MethodGet, "@evil.example/v1/leak", "sk_test_123", "", nil)

	assert.Error(t, err)
	assert.Nil(t, req)
	assert.Contains(t, err.Error(), `must begin with a single "/"`)
}

func TestRawRequestRejectsHostilePath(t *testing.T) {
	backend := GetBackend(APIBackend).(*BackendImplementation)

	// A hostile path must be refused before any connection is attempted.
	_, err := backend.RawRequest(http.MethodGet, "@evil.example/v1/leak", "sk_test_123", "", nil)

	assert.Error(t, err)
}

// A proxy or server that normalizes these paths would send each request to a
// different endpoint than the one the path was built for.
var dotSegmentPaths = []string{
	"/v1/checkout/sessions/.",
	"/v1/checkout/sessions/..",
	"/v1/customers/../payment_methods/pm_123",
	"/v1/customers/./payment_methods/pm_123",
	"/v1/customers/cus_123/sources/..?expand[]=customer",
	"/v2/core/accounts/.",
	// Some normalizers decode "%2E" to "." before removing dot segments.
	"/v1/checkout/sessions/%2E",
	"/v1/checkout/sessions/%2e%2E",
	"/v1/checkout/sessions/.%2E",
	// A proxy that decodes "%2F" before removing dot segments turns these into
	// real path separators.
	"/v1/coupons/x%2F..%2F..%2Fcustomers%2Fcus_B",
	"/v1/customers/cus_123/sources/..%2F..%2Fcus_B",
	"/v1/coupons/..%2fsummer",
}

func assertDotSegmentError(t *testing.T, err error, input string) {
	t.Helper()
	assert.Error(t, err, "expected an error for %q", input)
	assert.Contains(t, err.Error(), `may not contain a "." or ".." segment`)
}

// newRequestCountingConfig returns a backend config for a test server, and a
// function that reports how many requests the server has received.
func newRequestCountingConfig(t *testing.T) (*BackendConfig, func() int32) {
	var requests int32
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
	}))
	t.Cleanup(testServer.Close)

	config := &BackendConfig{
		LeveledLogger: nullLeveledLogger,
		URL:           String(testServer.URL),
	}
	return config, func() int32 { return atomic.LoadInt32(&requests) }
}

func TestValidatePathRejectsDotSegments(t *testing.T) {
	for _, path := range dotSegmentPaths {
		assertDotSegmentError(t, validatePath(path), path)
	}
}

func TestValidatePathDotSegmentErrorOmitsQueryString(t *testing.T) {
	err := validatePath("/v1/payment_intents/..?client_secret=pi_123_secret_456")

	assert.EqualError(t, err, `path may not contain a "." or ".." segment, got "/v1/payment_intents/.."`)
}

func TestRequestRejectsDotSegmentPathWithoutSendingRequest(t *testing.T) {
	config, requests := newRequestCountingConfig(t)
	backend := GetBackendWithConfig(APIBackend, config).(*BackendImplementation)

	for _, path := range dotSegmentPaths {
		err := backend.Call(http.MethodGet, path, "sk_test_123", nil, &CheckoutSession{})
		assertDotSegmentError(t, err, path)

		_, err = backend.RawRequest(http.MethodGet, path, "sk_test_123", "", nil)
		assertDotSegmentError(t, err, path)
	}

	assert.Zero(t, requests())
}

func TestClientRetrieveRejectsDotIDWithoutSendingRequest(t *testing.T) {
	config, requests := newRequestCountingConfig(t)
	sc := NewClient("sk_test_123", WithBackends(NewBackendsWithConfig(config)))

	for _, id := range []string{".", ".."} {
		_, err := sc.V1CheckoutSessions.Retrieve(context.Background(), id, nil)
		assertDotSegmentError(t, err, id)
	}

	assert.Zero(t, requests())
}

func TestClientRetrieveRejectsIDWithEncodedDotSegmentsWithoutSendingRequest(t *testing.T) {
	config, requests := newRequestCountingConfig(t)
	sc := NewClient("sk_test_123", WithBackends(NewBackendsWithConfig(config)))

	id := "x/../../customers/cus_B"
	_, err := sc.V1Coupons.Retrieve(context.Background(), id, nil)
	assertDotSegmentError(t, err, id)

	assert.Zero(t, requests())
}

func TestClientNestedRetrieveRejectsDotParentIDWithoutSendingRequest(t *testing.T) {
	config, requests := newRequestCountingConfig(t)
	sc := NewClient("sk_test_123", WithBackends(NewBackendsWithConfig(config)))

	_, err := sc.V1Customers.RetrievePaymentMethod(context.Background(), "pm_123", &CustomerRetrievePaymentMethodParams{
		Customer: String(".."),
	})
	assertDotSegmentError(t, err, "..")

	assert.Zero(t, requests())
}
