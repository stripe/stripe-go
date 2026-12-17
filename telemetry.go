package stripe

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"time"
)

// The number of requestMetric objects to buffer for client telemetry. When the
// buffer is full, new requestMetrics are dropped.
const telemetryBufferSize = 16

// Values for the `error` field of a request metric.
const (
	requestErrorTimeout         = "timeout"
	requestErrorConnection      = "connection_error"
	requestErrorInvalidResponse = "invalid_response"
	requestErrorAPI             = "api_error"
)

// telemetryUsageKey is the context key under which a request's usage tags are
// stored for telemetry.
type telemetryUsageKey struct{}

// bodyReadError marks an error that occurred while reading a response body, so
// that it can be told apart from a transport error. It is always unwrapped
// before being returned to callers.
type bodyReadError struct {
	err error
}

func (e *bodyReadError) Error() string { return e.err.Error() }
func (e *bodyReadError) Unwrap() error { return e.err }

// requestOutcome describes the final attempt of a client request.
type requestOutcome struct {
	requestID  string
	httpStatus int
	err        string
	startTime  time.Time
	retryCount int
	duration   time.Duration
}

// requestMetrics describes the outcome of the last request sent
type requestMetrics struct {
	RequestID         string   `json:"request_id,omitempty"`
	HTTPStatus        int      `json:"http_status,omitempty"`
	Error             string   `json:"error,omitempty"`
	RequestStartMS    int64    `json:"request_start_ms"`
	RetryCount        int      `json:"retry_count"`
	RequestDurationMS int      `json:"request_duration_ms"`
	RequestMetricID   string   `json:"request_metric_id"`
	Usage             []string `json:"usage,omitempty"`
}

// requestTelemetry contains the payload sent in the
// `X-Stripe-Client-Telemetry` header when BackendConfig.EnableTelemetry = true.
type requestTelemetry struct {
	LastRequestMetrics requestMetrics `json:"last_request_metrics"`
}

func (s *BackendImplementation) maybeSetTelemetryHeader(req *http.Request) {
	if s.enableTelemetry {
		select {
		case metrics := <-s.requestMetricsBuffer:
			metricsJSON, err := json.Marshal(&requestTelemetry{LastRequestMetrics: metrics})
			if err == nil {
				req.Header.Set("X-Stripe-Client-Telemetry", string(metricsJSON))
			} else {
				s.logWarnf(req.Context(), "Unable to encode client telemetry: %v", err)
			}
		default:
			// There are no metrics available, so don't send any.
			// This default case  needs to be here to prevent Do from blocking on an
			// empty requestMetricsBuffer.
		}
	}
}

// recordRequestMetrics buffers the outcome of a terminal client request so
// that it is sent with a subsequent request. It never affects the result of
// the request being recorded.
func (s *BackendImplementation) recordRequestMetrics(req *http.Request, outcome *requestOutcome) {
	if !s.enableTelemetry || outcome == nil {
		return
	}
	metricID, err := newUUID4()
	if err != nil {
		return
	}
	durationMS := int(outcome.duration / time.Millisecond)
	metrics := requestMetrics{
		RequestID:         outcome.requestID,
		HTTPStatus:        outcome.httpStatus,
		Error:             outcome.err,
		RequestStartMS:    outcome.startTime.UnixMilli(),
		RetryCount:        outcome.retryCount,
		RequestDurationMS: durationMS,
		RequestMetricID:   metricID,
	}
	if usage, _ := req.Context().Value(telemetryUsageKey{}).([]string); len(usage) > 0 {
		metrics.Usage = usage
	}
	select {
	case s.requestMetricsBuffer <- metrics:
	default:
	}
}

// withTelemetryUsage attaches the usage tags to the request so that they can
// be reported alongside the request's telemetry.
func withTelemetryUsage(req *http.Request, usage []string) *http.Request {
	if len(usage) == 0 {
		return req
	}
	return req.WithContext(context.WithValue(req.Context(), telemetryUsageKey{}, usage))
}

// classifyConnectionError reports whether a transport or body read error was
// a timeout, as opposed to some other connection problem.
func classifyConnectionError(err error) string {
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return requestErrorTimeout
	}
	return requestErrorConnection
}
