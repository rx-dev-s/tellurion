// Package observability — observed outbound HTTP transport for the
// Sprint 6 P0-3 observability stack.
package observability

import (
	"net/http"
)

// HTTPTransport wraps an http.RoundTripper and records every roundtrip in
// http_client_requests_total when Metrics is non-nil.
//
// This is a deliberately tiny implementation — it does NOT depend on the
// OpenTelemetry SDK so the dependency surface stays small for Sprint 6.
type HTTPTransport struct {
	Base http.RoundTripper
	// Metrics is optional; when non-nil, every roundtrip records
	// one observation in http_client_requests_total.
	Metrics *Metrics
	// Service is the label value used for http_client_requests_total
	// (e.g. "data", "strategy", "llm").
	Service string
}

// RoundTrip implements http.RoundTripper.
func (t *HTTPTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	resp, err := base.RoundTrip(req)
	if t.Metrics != nil {
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		t.Metrics.ObserveHTTP(t.Service, status)
	}
	return resp, err
}
