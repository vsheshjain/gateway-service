package middleware

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2"

	authdom "gateway-service/internal/domain/auth"
	"gateway-service/internal/usecase"
)

func Auth(uc *usecase.Usecase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		authCtx, err := uc.Auth.AuthenticateRequest(c.UserContext(), authHeader)
		if err != nil {
			if errors.Is(err, authdom.ErrMissingAuthorization) ||
				errors.Is(err, authdom.ErrInvalidAuthorization) ||
				errors.Is(err, authdom.ErrInvalidAPIKey) ||
				errors.Is(err, authdom.ErrRevokedAPIKey) ||
				errors.Is(err, authdom.ErrExpiredAPIKey) ||
				errors.Is(err, authdom.ErrAuthContextFetch) {
				return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
					"error":   "unauthorized",
					"message": "Invalid or expired API key.",
				})
			}

			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error":   "auth_failure",
				"message": "Authentication middleware failed.",
			})
		}

		c.Locals("auth_context", authCtx)
		return c.Next()
	}
}
