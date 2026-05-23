package sentry

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/getsentry/sentry-go"
	sentryfiber "github.com/getsentry/sentry-go/fiber"
	"github.com/gofiber/fiber/v2"
)

var enabled bool

type Config struct {
	DSN              string
	Environment      string
	TracesSampleRate float64
	Debug            bool
}

func Init(cfg Config) error {
	if strings.TrimSpace(cfg.DSN) == "" {
		enabled = false
		log.Println("observability: SENTRY_DSN not set, tracing disabled")
		return nil
	}

	sampleRate := cfg.TracesSampleRate
	if sampleRate <= 0 {
		sampleRate = 1.0
	}
	if sampleRate > 1 {
		sampleRate = 1
	}

	err := sentry.Init(sentry.ClientOptions{
		Dsn:              cfg.DSN,
		Environment:      cfg.Environment,
		EnableTracing:    true,
		TracesSampleRate: sampleRate,
		Debug:            cfg.Debug,
		DisableMetrics:   false,
		BeforeSend:       scrubEvent,
	})
	if err != nil {
		return err
	}

	enabled = true
	log.Printf("observability: Sentry enabled (environment=%s, traces_sample_rate=%.2f)", cfg.Environment, sampleRate)
	return nil
}

func Enabled() bool {
	return enabled
}

func Flush(timeout time.Duration) {
	if !enabled {
		return
	}
	sentry.Flush(timeout)
}

func StartSpan(ctx context.Context, op, description string) (context.Context, func()) {
	if !enabled {
		return ctx, func() {}
	}

	span := sentry.StartSpan(ctx, op, sentry.WithDescription(description))
	return span.Context(), func() { span.Finish() }
}

func SpanFromContext(ctx context.Context) *sentry.Span {
	return sentry.SpanFromContext(ctx)
}

func SetSpanTags(ctx context.Context, tags map[string]string) {
	if !enabled {
		return
	}
	span := sentry.SpanFromContext(ctx)
	if span == nil {
		return
	}
	for key, value := range tags {
		span.SetTag(key, value)
	}
}

func SetSpanHTTPStatus(ctx context.Context, statusCode int) {
	if !enabled {
		return
	}
	span := sentry.SpanFromContext(ctx)
	if span == nil {
		return
	}
	span.Status = httpStatusToSpanStatus(statusCode)
	span.SetData("http.status_code", statusCode)
}

// CaptureError reports via the hub on ctx when present (e.g. span context).
// Prefer CaptureErrorFiber in Fiber handlers so each request stays isolated.
func CaptureError(ctx context.Context, err error) {
	if !enabled || err == nil {
		return
	}
	if hub := sentry.GetHubFromContext(ctx); hub != nil {
		hub.CaptureException(err)
	}
}

// CaptureErrorFiber uses sentryfiber.GetHubFromContext per Sentry Fiber SDK guidance.
func CaptureErrorFiber(c *fiber.Ctx, err error) {
	if !enabled || err == nil || c == nil {
		return
	}
	if hub := sentryfiber.GetHubFromContext(c); hub != nil {
		hub.CaptureException(err)
	}
}

// SetRequestTags sets tags on the hub from a context (span / transaction context).
func SetRequestTags(ctx context.Context, tags map[string]string) {
	if !enabled {
		return
	}
	if hub := sentry.GetHubFromContext(ctx); hub != nil {
		setHubTags(hub, tags)
	}
}

// SetRequestTagsFiber sets tags on the request hub (call only after sentryfiber middleware).
func SetRequestTagsFiber(c *fiber.Ctx, tags map[string]string) {
	if !enabled || c == nil {
		return
	}
	if hub := sentryfiber.GetHubFromContext(c); hub != nil {
		setHubTags(hub, tags)
	}
}

func setHubTags(hub *sentry.Hub, tags map[string]string) {
	for key, value := range tags {
		hub.Scope().SetTag(key, value)
	}
}

func scrubEvent(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
	if event == nil {
		return event
	}

	if event.Request != nil {
		if event.Request.Headers != nil {
			delete(event.Request.Headers, "Authorization")
			delete(event.Request.Headers, "authorization")
			delete(event.Request.Headers, "Cookie")
			delete(event.Request.Headers, "cookie")
		}
		event.Request.Cookies = ""
	}

	return event
}

func httpStatusToSpanStatus(statusCode int) sentry.SpanStatus {
	switch {
	case statusCode >= 500:
		return sentry.SpanStatusInternalError
	case statusCode == 429:
		return sentry.SpanStatusResourceExhausted
	case statusCode == 404:
		return sentry.SpanStatusNotFound
	case statusCode == 403:
		return sentry.SpanStatusPermissionDenied
	case statusCode == 401:
		return sentry.SpanStatusUnauthenticated
	case statusCode >= 400:
		return sentry.SpanStatusInvalidArgument
	default:
		return sentry.SpanStatusOK
	}
}
