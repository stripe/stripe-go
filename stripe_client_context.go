package stripe

import (
	"bytes"
	"reflect"
)

// withStripeContext returns a copy of c whose requests send stripeContext as
// their Stripe-Context, unless a request sets its own, or no Stripe-Context
// when stripeContext is empty. c is not modified.
//
// The copy has its own Backends and its own copy of each of the SDK's backends,
// so their settings (URL, retries, default Stripe-Context, usage) are
// independent: changing one client doesn't affect the other. It shares these
// with c:
//   - the *http.Client and its connection pool, so it reuses c's connections
//   - the logger
//   - the telemetry buffer, so metrics from either client's requests can be
//     sent on the other's next request, as they are between goroutines that
//     share one client
//
// A non-empty context is set on each request's params rather than on the
// backends, so it also reaches backends that aren't the SDK's own, such as
// mocks.
func (c Client) withStripeContext(stripeContext string) Client {
	if c.backends == nil {
		return c
	}

	scope := func(b Backend) Backend {
		b = copyWithoutStripeContext(b)
		if b == nil || stripeContext == "" {
			return b
		}
		return &contextBackend{B: b, StripeContext: stripeContext}
	}
	backends := &Backends{
		API:         scope(c.backends.API),
		Connect:     scope(c.backends.Connect),
		Uploads:     scope(c.backends.Uploads),
		MeterEvents: scope(c.backends.MeterEvents),
	}
	if c.backends.config != nil {
		config := *c.backends.config
		config.StripeContext = nil
		if stripeContext != "" {
			config.StripeContext = String(stripeContext)
		}
		backends.config = &config
	}

	key := ""
	if c.key != nil {
		key = *c.key
	}
	return *NewClient(key, WithBackends(backends))
}

// copyWithoutStripeContext returns a copy of one of the SDK's own backends
// with no default Stripe-Context. Any other Backend, such as a mock, is returned
// as is: the SDK keeps no settings on it to copy or clear.
func copyWithoutStripeContext(b Backend) Backend {
	switch backend := b.(type) {
	case *BackendImplementation:
		if backend == nil {
			return b
		}
		copied := *backend
		copied.StripeContext = nil
		return &copied
	case *UsageBackend:
		if backend == nil {
			return b
		}
		return &UsageBackend{
			B:     copyWithoutStripeContext(backend.B),
			Usage: append([]string(nil), backend.Usage...),
		}
	default:
		return b
	}
}

// contextBackend sends StripeContext on every request whose params don't set a
// Stripe-Context of their own.
type contextBackend struct {
	B             Backend
	StripeContext string
}

// withContext sets the Stripe-Context on params for one call and puts the
// caller's value back afterwards, so params reused with another client don't
// carry this client's context.
func (b *contextBackend) withContext(params *Params, call func() error) error {
	if params == nil || params.StripeContext != nil {
		return call()
	}
	params.StripeContext = String(b.StripeContext)
	defer func() { params.StripeContext = nil }()
	return call()
}

func (b *contextBackend) Call(method, path, key string, params ParamsContainer, v LastResponseSetter) error {
	return b.withContext(paramsOf(params), func() error {
		return b.B.Call(method, path, key, params, v)
	})
}

func (b *contextBackend) CallStreaming(method, path, key string, params ParamsContainer, v StreamingLastResponseSetter) error {
	return b.withContext(paramsOf(params), func() error {
		return b.B.CallStreaming(method, path, key, params, v)
	})
}

func (b *contextBackend) CallRaw(method, path, key string, body []byte, params *Params, v LastResponseSetter) error {
	return b.withContext(params, func() error {
		return b.B.CallRaw(method, path, key, body, params, v)
	})
}

func (b *contextBackend) CallMultipart(method, path, key, boundary string, body *bytes.Buffer, params *Params, v LastResponseSetter) error {
	return b.withContext(params, func() error {
		return b.B.CallMultipart(method, path, key, boundary, body, params, v)
	})
}

func (b *contextBackend) SetMaxNetworkRetries(maxNetworkRetries int64) {
	b.B.SetMaxNetworkRetries(maxNetworkRetries)
}

// paramsOf returns the Params of a container, or nil for a nil container,
// including a typed nil pointer.
func paramsOf(params ParamsContainer) *Params {
	if r := reflect.ValueOf(params); r.Kind() != reflect.Ptr || r.IsNil() {
		return nil
	}
	return params.GetParams()
}
