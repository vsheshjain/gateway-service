package middleware

import (
	"errors"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	authdom "gateway-service/internal/domain/auth"
	tadom "gateway-service/internal/domain/tieraccess"
	obsentry "gateway-service/internal/observability/sentry"
	"gateway-service/internal/usecase"
)

func TierAccess(uc *usecase.Usecase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		stageStart := time.Now()
		defer func() { obsentry.RecordMiddlewareLatency(c, "tier_access", stageStart) }()

		ctx, finish := obsentry.StartSpan(c.UserContext(), "middleware.tier_access", "Check tier access")
		defer finish()
		c.SetUserContext(ctx)

		rawAuthContext := c.Locals("auth_context")
		authCtx, ok := rawAuthContext.(authdom.AuthContext)
		if !ok {
			obsentry.SetSpanHTTPStatus(ctx, http.StatusInternalServerError)
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error":   "tier_access_failure",
				"message": "Tier access middleware failed.",
			})
		}

		result, err := uc.TierAccess.CheckRequest(ctx, authCtx, c.Method(), c.Path())
		if err == nil {
			obsentry.SetSpanTags(ctx, map[string]string{
				"tier":     result.Tier,
				"endpoint": result.Endpoint,
			})
		}

		if err != nil {
			if errors.Is(err, tadom.ErrTierAccessDenied) || errors.Is(err, tadom.ErrTierPolicyNotFound) {
				obsentry.SetSpanHTTPStatus(ctx, http.StatusForbidden)
				return c.Status(http.StatusForbidden).JSON(fiber.Map{
					"error":   "tier_access_denied",
					"message": "Current subscription tier does not allow access to this endpoint.",
				})
			}

			obsentry.SetSpanHTTPStatus(ctx, http.StatusInternalServerError)
			obsentry.CaptureErrorFiber(c, err)
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error":   "tier_access_failure",
				"message": "Tier access middleware failed.",
			})
		}

		obsentry.SetSpanHTTPStatus(ctx, http.StatusOK)
		return c.Next()
	}
}
