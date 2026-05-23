package sentry

import (
	"context"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/getsentry/sentry-go/attribute"
	"github.com/gofiber/fiber/v2"

	authdom "gateway-service/internal/domain/auth"
)

const (
	MetricHTTPRequestLatency      = "gateway.http.request.latency"
	MetricMiddlewareLatency       = "gateway.middleware.latency"
	MetricRouteResolutionLatency  = "gateway.route_resolution.latency"
	MetricProxyLatency            = "gateway.proxy.latency"
	MetricHTTPClientLatency       = "gateway.http.client.latency"
)

// RecordLatency emits a distribution metric in milliseconds (Sentry metrics API).
func RecordLatency(ctx context.Context, name string, latencyMs float64, attrs ...attribute.Builder) {
	if !enabled {
		return
	}
	meter := sentry.NewMeter(ctx)
	meter.Distribution(name, latencyMs,
		sentry.WithUnit(sentry.UnitMillisecond),
		sentry.WithAttributes(attrs...),
	)
}

// RecordLatencyFiber binds metrics to the request hub via UserContext.
func RecordLatencyFiber(c *fiber.Ctx, name string, latencyMs float64, attrs ...attribute.Builder) {
	if c == nil {
		return
	}
	RecordLatency(c.UserContext(), name, latencyMs, attrs...)
}

// RecordHTTPRequestLatency records end-to-end handler latency for any route.
func RecordHTTPRequestLatency(c *fiber.Ctx, duration time.Duration) {
	if !enabled || c == nil {
		return
	}

	status := c.Response().StatusCode()
	attrs := []attribute.Builder{
		attribute.String("http.method", c.Method()),
		attribute.String("http.route", c.Route().Path),
		attribute.Int("http.status_code", status),
	}
	if tier, ok := tierFromFiber(c); ok {
		attrs = append(attrs, attribute.String("tier", tier))
	}

	RecordLatencyFiber(c, MetricHTTPRequestLatency, float64(duration.Milliseconds()), attrs...)
}

// RecordMiddlewareLatency records per-middleware stage latency.
func RecordMiddlewareLatency(c *fiber.Ctx, stage string, start time.Time) {
	if !enabled || c == nil {
		return
	}

	attrs := []attribute.Builder{
		attribute.String("middleware", stage),
		attribute.String("http.method", c.Method()),
		attribute.String("http.route", c.Route().Path),
		attribute.Int("http.status_code", c.Response().StatusCode()),
	}
	if tier, ok := tierFromFiber(c); ok {
		attrs = append(attrs, attribute.String("tier", tier))
	}

	RecordLatencyFiber(c, MetricMiddlewareLatency, float64(time.Since(start).Milliseconds()), attrs...)
}

// RecordRouteResolutionLatency records route lookup duration inside the gateway usecase.
func RecordRouteResolutionLatency(ctx context.Context, method, route string, start time.Time) {
	RecordLatency(ctx, MetricRouteResolutionLatency, float64(time.Since(start).Milliseconds()),
		attribute.String("http.method", method),
		attribute.String("http.route", route),
	)
}

// RecordProxyLatency records upstream forward duration inside the gateway usecase.
func RecordProxyLatency(ctx context.Context, method, route string, upstreamStatus int, start time.Time) {
	RecordLatency(ctx, MetricProxyLatency, float64(time.Since(start).Milliseconds()),
		attribute.String("http.method", method),
		attribute.String("http.route", route),
		attribute.Int("upstream.status_code", upstreamStatus),
	)
}

// RecordHTTPClientLatency records outbound HTTP call duration (profile service, upstream).
func RecordHTTPClientLatency(ctx context.Context, operation, method, target string, statusCode int, start time.Time) {
	RecordLatency(ctx, MetricHTTPClientLatency, float64(time.Since(start).Milliseconds()),
		attribute.String("operation", operation),
		attribute.String("http.method", method),
		attribute.String("http.target", target),
		attribute.Int("http.status_code", statusCode),
	)
}

func tierFromFiber(c *fiber.Ctx) (string, bool) {
	raw := c.Locals("auth_context")
	authCtx, ok := raw.(authdom.AuthContext)
	if !ok || authCtx.Tier == "" {
		return "", false
	}
	return authCtx.Tier, true
}
