package middleware

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	authdom "gateway-service/internal/domain/auth"
	fgdom "gateway-service/internal/domain/featuregate"
	obsentry "gateway-service/internal/observability/sentry"
	"gateway-service/internal/usecase"
)

func FeatureGate(uc *usecase.Usecase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		stageStart := time.Now()
		defer func() { obsentry.RecordMiddlewareLatency(c, "feature_gate", stageStart) }()

		ctx, finish := obsentry.StartSpan(c.UserContext(), "middleware.feature_gate", "Evaluate feature gate")
		defer finish()
		c.SetUserContext(ctx)

		rawAuthContext := c.Locals("auth_context")
		authCtx, ok := rawAuthContext.(authdom.AuthContext)
		if !ok {
			obsentry.SetSpanHTTPStatus(ctx, http.StatusInternalServerError)
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error":   "feature_gate_failure",
				"message": "Feature gating middleware failed.",
			})
		}

		result, err := uc.FeatureGate.CheckRequest(ctx, authCtx, c.Method(), c.Path())
		if err == nil && result.ConfigKey != "" {
			obsentry.SetSpanTags(ctx, map[string]string{
				"config_key":      result.ConfigKey,
				"evaluated_value": strconv.Itoa(result.EvaluatedValue),
			})
		}

		if err != nil {
			if errors.Is(err, fgdom.ErrFeatureGateDenied) {
				obsentry.SetSpanHTTPStatus(ctx, http.StatusForbidden)
				return c.Status(http.StatusForbidden).JSON(fiber.Map{
					"error":   "feature_gate_denied",
					"message": "Feature is not enabled for this user.",
				})
			}

			obsentry.SetSpanHTTPStatus(ctx, http.StatusInternalServerError)
			obsentry.CaptureErrorFiber(c, err)
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error":   "feature_gate_failure",
				"message": "Feature gating middleware failed.",
			})
		}

		obsentry.SetSpanHTTPStatus(ctx, http.StatusOK)
		return c.Next()
	}
}
