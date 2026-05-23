package server

import (
	"fmt"
	"time"

	sentryfiber "github.com/getsentry/sentry-go/fiber"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"

	obsentry "gateway-service/internal/observability/sentry"
	servermw "gateway-service/internal/server/middleware"
)

func (s *FiberServer) RegisterFiberRoutes() {
	// Apply CORS middleware
	s.App.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS,PATCH",
		AllowHeaders:     "Accept,Authorization,Content-Type",
		AllowCredentials: false, // credentials require explicit origins
		MaxAge:           300,
	}))

	if obsentry.Enabled() {
		// sentry.Init must run in main before routes (see cmd/api/main.go).
		s.App.Use(sentryfiber.New(sentryfiber.Options{
			Repanic: true,
			// WaitForDelivery false: Fiber recover + graceful shutdown use Flush instead.
		}))
	}

	s.App.Use(requestIDMiddleware)

	if obsentry.Enabled() {
		s.App.Use(servermw.LatencyMetrics())
	}

	s.App.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"service": "gateway-service",
			"status":  "up",
		})
	})

	s.App.Get("/health", s.healthHandler)

	adminAuth := s.App.Group("/admin/v1/auth")
	s.authController.RegisterRoutes(adminAuth)

	v1 := s.App.Group("/v1")
	s.gatewayController.RegisterRoutes(
		v1,
		servermw.Auth(s.uc),
		servermw.RateLimit(s.uc),
		servermw.TierAccess(s.uc),
		servermw.FeatureGate(s.uc),
	)

}

func requestIDMiddleware(c *fiber.Ctx) error {
	requestID := c.Get("X-Request-Id")
	if requestID == "" {
		requestID = fmt.Sprintf("req-%d", time.Now().UnixNano())
	}

	c.Set("X-Request-Id", requestID)
	if requestID != "" {
		obsentry.SetRequestTagsFiber(c, map[string]string{
			"request_id": requestID,
		})
	}
	return c.Next()
}

func (s *FiberServer) healthHandler(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"service":          "gateway-service",
		"status":           "up",
		"middleware_chain": "auth -> rate_limit -> tier_access -> feature_gate -> route_resolution -> proxy",
	})
}
