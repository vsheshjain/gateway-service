package server

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"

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

	s.App.Use(requestIDMiddleware)

	s.App.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"service": "gateway-service",
			"status":  "up",
		})
	})

	s.App.Get("/health", s.healthHandler)

	adminAuth := s.App.Group("/admin/v1/auth")
	s.authController.RegisterRoutes(adminAuth)

	v1 := s.App.Group("/v1", servermw.Auth(s.uc), servermw.RateLimit(s.uc), servermw.TierAccess(s.uc), servermw.FeatureGate(s.uc))
	s.gatewayController.RegisterRoutes(v1)

}

func requestIDMiddleware(c *fiber.Ctx) error {
	requestID := c.Get("X-Request-Id")
	if requestID == "" {
		requestID = fmt.Sprintf("req-%d", time.Now().UnixNano())
	}

	c.Set("X-Request-Id", requestID)
	return c.Next()
}

func (s *FiberServer) healthHandler(c *fiber.Ctx) error {
	status := s.uc.Gateway.RouteCacheStatus()

	return c.JSON(fiber.Map{
		"service":          "gateway-service",
		"status":           "up",
		"route_cache":      status.Loaded,
		"route_count":      status.RouteCount,
		"route_refreshed":  status.LastRefresh.Format(time.RFC3339),
		"middleware_chain": "auth -> rate_limit -> tier_access -> feature_gate -> route_resolution -> proxy",
	})
}
