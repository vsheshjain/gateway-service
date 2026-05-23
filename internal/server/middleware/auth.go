package middleware

import (
	"errors"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	authdom "gateway-service/internal/domain/auth"
	obsentry "gateway-service/internal/observability/sentry"
	"gateway-service/internal/usecase"
)

func Auth(uc *usecase.Usecase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		stageStart := time.Now()
		defer func() { obsentry.RecordMiddlewareLatency(c, "auth", stageStart) }()

		ctx, finish := obsentry.StartSpan(c.UserContext(), "middleware.auth", "Authenticate request")
		defer finish()
		c.SetUserContext(ctx)

		authHeader := c.Get("Authorization")
		authCtx, err := uc.Auth.AuthenticateRequest(ctx, authHeader)
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, authdom.ErrMissingAuthorization) ||
				errors.Is(err, authdom.ErrInvalidAuthorization) ||
				errors.Is(err, authdom.ErrInvalidAPIKey) ||
				errors.Is(err, authdom.ErrRevokedAPIKey) ||
				errors.Is(err, authdom.ErrExpiredAPIKey) ||
				errors.Is(err, authdom.ErrAuthContextFetch) {
				status = http.StatusUnauthorized
			}
			obsentry.SetSpanHTTPStatus(ctx, status)
			if status == http.StatusInternalServerError {
				obsentry.CaptureErrorFiber(c, err)
			}

			if status == http.StatusUnauthorized {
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

		obsentry.SetSpanTags(ctx, map[string]string{
			"profile_id": authCtx.ProfileID,
			"tier":       authCtx.Tier,
		})
		obsentry.SetRequestTagsFiber(c, map[string]string{
			"profile_id": authCtx.ProfileID,
			"tier":       authCtx.Tier,
		})
		obsentry.SetSpanHTTPStatus(ctx, http.StatusOK)

		c.Locals("auth_context", authCtx)
		return c.Next()
	}
}
