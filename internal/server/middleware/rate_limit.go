package middleware

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2"

	authdom "gateway-service/internal/domain/auth"
	rldom "gateway-service/internal/domain/ratelimit"
	"gateway-service/internal/usecase"
)

func RateLimit(uc *usecase.Usecase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		rawAuthContext := c.Locals("auth_context")
		authCtx, ok := rawAuthContext.(authdom.AuthContext)
		if !ok {
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error":   "rate_limit_failure",
				"message": "Rate limiting middleware failed.",
			})
		}

		_, err := uc.RateLimit.CheckRequest(c.UserContext(), authCtx)
		if err != nil {
			if errors.Is(err, rldom.ErrRateLimitExceeded) {
				return c.Status(http.StatusTooManyRequests).JSON(fiber.Map{
					"error":   "rate_limit_exceeded",
					"message": "Rate limit exceeded for current subscription tier.",
				})
			}

			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error":   "rate_limit_failure",
				"message": "Rate limiting middleware failed.",
			})
		}

		return c.Next()
	}
}
