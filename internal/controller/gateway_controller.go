package controller

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"gateway-service/internal/domain"
	"gateway-service/internal/usecase"
)

type GatewayController struct {
	gatewayUsecase usecase.GatewayUsecase
}

func NewGatewayController(gatewayUsecase usecase.GatewayUsecase) *GatewayController {
	return &GatewayController{
		gatewayUsecase: gatewayUsecase,
	}
}

func (g *GatewayController) RegisterRoutes(v1 fiber.Router) {
	v1.Post("/translate", g.ProxyHandler)
	v1.Post("/transliterate", g.ProxyHandler)
	v1.Post("/speech-to-text", g.ProxyHandler)
	v1.Post("/text-to-speech", g.ProxyHandler)
	v1.Post("/translate/batch", g.ProxyHandler)
	v1.Post("/speech-to-text-translate", g.ProxyHandler)
	v1.Post("/agents/create", g.ProxyHandler)
	v1.Get("/agents/:id/analytics", g.ProxyHandler)
}

func (g *GatewayController) ProxyHandler(c *fiber.Ctx) error {
	start := time.Now()
	req := domain.GatewayRequest{
		Method:  c.Method(),
		Path:    c.Path(),
		Headers: flattenHeaderValues(c.GetReqHeaders()),
		Query:   c.Queries(),
		Body:    append([]byte(nil), c.Body()...),
	}

	resp, err := g.gatewayUsecase.HandleProxy(c.UserContext(), req)
	if err != nil {
		return g.writeError(c, err)
	}

	for key, value := range resp.Headers {
		if strings.EqualFold(key, "content-length") || strings.EqualFold(key, "transfer-encoding") {
			continue
		}
		c.Set(key, value)
	}

	log.Printf(
		`{"layer":"controller","event":"proxy_success","method":"%s","path":"%s","status":%d,"latency_ms":%d}`,
		req.Method,
		req.Path,
		resp.StatusCode,
		time.Since(start).Milliseconds(),
	)

	return c.Status(resp.StatusCode).Send(resp.Body)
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
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "route_not_found",
			"message": "No route mapping found for this endpoint.",
		})
	case errors.Is(err, domain.ErrMethodNotAllowed):
		return c.Status(http.StatusMethodNotAllowed).JSON(fiber.Map{
			"error":   "method_not_allowed",
			"message": "HTTP method is not allowed for this endpoint.",
		})
	default:
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{
			"error":   "upstream_failure",
			"message": "Unable to fetch response from upstream service.",
		})
	}
}
