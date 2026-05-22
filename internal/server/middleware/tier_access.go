package middleware

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2"

	authdom "gateway-service/internal/domain/auth"
	tadom "gateway-service/internal/domain/tieraccess"
	"gateway-service/internal/usecase"
)

func TierAccess(uc *usecase.Usecase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		rawAuthContext := c.Locals("auth_context")
		authCtx, ok := rawAuthContext.(authdom.AuthContext)
		if !ok {
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error":   "tier_access_failure",
				"message": "Tier access middleware failed.",
			})
		}

		_, err := uc.TierAccess.CheckRequest(c.UserContext(), authCtx, c.Method(), c.Path())
		if err != nil {
			if errors.Is(err, tadom.ErrTierAccessDenied) || errors.Is(err, tadom.ErrTierPolicyNotFound) {
				return c.Status(http.StatusForbidden).JSON(fiber.Map{
					"error":   "tier_access_denied",
					"message": "Current subscription tier does not allow access to this endpoint.",
				})
			}

			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error":   "tier_access_failure",
				"message": "Tier access middleware failed.",
			})
		}

		return c.Next()
	}
}
