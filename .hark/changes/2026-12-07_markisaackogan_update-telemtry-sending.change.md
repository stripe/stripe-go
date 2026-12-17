---
title: Add HTTPStatus, Error, RequestStartMS, RetryCount, and RequestMetricID to telemetry calls
semver_level: patch
released_in_version: 87.3.0
---

- The client telemetry header (`X-Stripe-Client-Telemetry`, on by default) now reports more about each request: the HTTP status, an error category (`timeout`, `connection_error`, `invalid_response` or `api_error`), the request start time, the retry count and a unique metric ID.
- Metrics are now also recorded for requests that fail or get no response, and for responses with no `Request-Id` header. Previously these were skipped.
- Telemetry is still sent on the next request, and still only when `EnableTelemetry` is true. Set `EnableTelemetry: false` on a `BackendConfig`, or set the global `stripe.EnableTelemetry = false`, to turn it off. There are no changes to the public API.
