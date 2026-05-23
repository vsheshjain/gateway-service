package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"

	obsentry "gateway-service/internal/observability/sentry"
)

// LatencyMetrics records gateway.http.request.latency for every HTTP request.
func LatencyMetrics() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		obsentry.RecordHTTPRequestLatency(c, time.Since(start))
		return err
	}
}
