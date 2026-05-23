package controller

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	authdom "gateway-service/internal/domain/auth"
	"gateway-service/internal/domain"
	domaingw "gateway-service/internal/domain/gateway"
	obsentry "gateway-service/internal/observability/sentry"
	"gateway-service/internal/usecase"
)

type GatewayController struct {
	uc *usecase.Usecase
}

func NewGatewayController(uc *usecase.Usecase) *GatewayController {
	return &GatewayController{uc: uc}
}

func (g *GatewayController) RegisterRoutes(v1 fiber.Router, middleware ...fiber.Handler) {
	handlers := append(append([]fiber.Handler{}, middleware...), g.ProxyHandler)

	v1.Post("/translate", handlers...)
	v1.Post("/transliterate", handlers...)
	v1.Post("/speech-to-text", handlers...)
	v1.Post("/text-to-speech", handlers...)
	v1.Post("/translate/batch", handlers...)
	v1.Post("/speech-to-text-translate", handlers...)
	v1.Post("/agents/create", handlers...)
	v1.Get("/agents/:id/analytics", handlers...)
}

func (g *GatewayController) ProxyHandler(c *fiber.Ctx) error {
	start := time.Now()
	req := domaingw.Request{
		Method:  c.Method(),
		Path:    c.Path(),
		Headers: flattenHeaderValues(c.GetReqHeaders()),
		Query:   c.Queries(),
		Body:    append([]byte(nil), c.Body()...),
	}

	g.setProxyRequestTags(c)

	resp, err := g.uc.Gateway.HandleProxy(c.UserContext(), req)
	if err != nil {
		return g.writeError(c, err)
	}

	for key, value := range resp.Headers {
		if strings.EqualFold(key, "content-length") || strings.EqualFold(key, "transfer-encoding") {
			continue
		}
		c.Set(key, value)
	}

	obsentry.SetSpanHTTPStatus(c.UserContext(), resp.StatusCode)

	log.Printf(
		`{"layer":"controller","event":"proxy_success","method":"%s","path":"%s","status":%d,"latency_ms":%d}`,
		req.Method,
		req.Path,
		resp.StatusCode,
		time.Since(start).Milliseconds(),
	)

	return c.Status(resp.StatusCode).Send(resp.Body)
}

func (g *GatewayController) setProxyRequestTags(c *fiber.Ctx) {
	tags := map[string]string{
		"http.method": c.Method(),
		"http.route":  c.Route().Path,
	}
	if raw := c.Locals("auth_context"); raw != nil {
		if authCtx, ok := raw.(authdom.AuthContext); ok {
			tags["profile_id"] = authCtx.ProfileID
			tags["tier"] = authCtx.Tier
		}
	}
	obsentry.SetRequestTagsFiber(c, tags)
}

func flattenHeaderValues(headers map[string][]string) map[string]string {
	out := make(map[string]string, len(headers))
	for key, values := range headers {
		if len(values) == 0 {
			continue
		}
		out[key] = values[0]
	}
	return out
}

func (g *GatewayController) writeError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrRouteNotFound):
		obsentry.SetSpanHTTPStatus(c.UserContext(), http.StatusNotFound)
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "route_not_found",
			"message": "No route mapping found for this endpoint.",
		})
	case errors.Is(err, domain.ErrMethodNotAllowed):
		obsentry.SetSpanHTTPStatus(c.UserContext(), http.StatusMethodNotAllowed)
		return c.Status(http.StatusMethodNotAllowed).JSON(fiber.Map{
			"error":   "method_not_allowed",
			"message": "HTTP method is not allowed for this endpoint.",
		})
	default:
		obsentry.SetSpanHTTPStatus(c.UserContext(), http.StatusBadGateway)
		obsentry.CaptureErrorFiber(c, err)
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{
			"error":   "upstream_failure",
			"message": "Unable to fetch response from upstream service.",
		})
	}
}
