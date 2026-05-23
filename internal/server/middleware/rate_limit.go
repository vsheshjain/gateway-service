package middleware

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	authdom "gateway-service/internal/domain/auth"
	rldom "gateway-service/internal/domain/ratelimit"
	obsentry "gateway-service/internal/observability/sentry"
	"gateway-service/internal/usecase"
)

func RateLimit(uc *usecase.Usecase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		stageStart := time.Now()
		defer func() { obsentry.RecordMiddlewareLatency(c, "rate_limit", stageStart) }()

		ctx, finish := obsentry.StartSpan(c.UserContext(), "middleware.rate_limit", "Check rate limit")
		defer finish()
		c.SetUserContext(ctx)

		rawAuthContext := c.Locals("auth_context")
		authCtx, ok := rawAuthContext.(authdom.AuthContext)
		if !ok {
			obsentry.SetSpanHTTPStatus(ctx, http.StatusInternalServerError)
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error":   "rate_limit_failure",
				"message": "Rate limiting middleware failed.",
			})
		}

		result, err := uc.RateLimit.CheckRequest(ctx, authCtx)
		if err == nil {
			obsentry.SetSpanTags(ctx, map[string]string{
				"tier":              result.Tier,
				"allowed":           strconv.FormatBool(result.Allowed),
				"fail_open":         strconv.FormatBool(result.FailOpen),
				"remaining_tokens":  strconv.FormatFloat(result.RemainingTokens, 'f', -1, 64),
			})
		}

		if err != nil {
			if errors.Is(err, rldom.ErrRateLimitExceeded) {
				obsentry.SetSpanHTTPStatus(ctx, http.StatusTooManyRequests)
				return c.Status(http.StatusTooManyRequests).JSON(fiber.Map{
					"error":   "rate_limit_exceeded",
					"message": "Rate limit exceeded for current subscription tier.",
				})
			}

			obsentry.SetSpanHTTPStatus(ctx, http.StatusInternalServerError)
			obsentry.CaptureErrorFiber(c, err)
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error":   "rate_limit_failure",
				"message": "Rate limiting middleware failed.",
			})
		}

		obsentry.SetSpanHTTPStatus(ctx, http.StatusOK)
		return c.Next()
	}
}
