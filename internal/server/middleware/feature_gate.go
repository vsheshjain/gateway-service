package middleware

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2"

	authdom "gateway-service/internal/domain/auth"
	fgdom "gateway-service/internal/domain/featuregate"
	"gateway-service/internal/usecase"
)

func FeatureGate(uc *usecase.Usecase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		rawAuthContext := c.Locals("auth_context")
		authCtx, ok := rawAuthContext.(authdom.AuthContext)
		if !ok {
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error":   "feature_gate_failure",
				"message": "Feature gating middleware failed.",
			})
		}

		_, err := uc.FeatureGate.CheckRequest(c.UserContext(), authCtx, c.Method(), c.Path())
		if err != nil {
			if errors.Is(err, fgdom.ErrFeatureGateDenied) {
				return c.Status(http.StatusForbidden).JSON(fiber.Map{
					"error":   "feature_gate_denied",
					"message": "Feature is not enabled for this user.",
				})
			}

			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error":   "feature_gate_failure",
				"message": "Feature gating middleware failed.",
			})
		}

		return c.Next()
	}
}
