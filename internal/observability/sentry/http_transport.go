package sentry

import (
	"fmt"
	"net/http"
	"time"
)

type instrumentedTransport struct {
	base http.RoundTripper
}

func NewHTTPTransport(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return &instrumentedTransport{base: base}
}

func (t *instrumentedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()
	ctx, finish := StartSpan(req.Context(), "http.client", fmt.Sprintf("%s %s", req.Method, req.URL.String()))
	defer finish()

	resp, err := t.base.RoundTrip(req.WithContext(ctx))
	statusCode := 0
	if resp != nil {
		statusCode = resp.StatusCode
		SetSpanHTTPStatus(ctx, statusCode)
	}
	if err != nil {
		CaptureError(ctx, err)
	} else {
		RecordHTTPClientLatency(ctx, "http.client", req.Method, req.URL.String(), statusCode, start)
	}
	return resp, err
}
