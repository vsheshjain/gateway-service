package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	authdom "gateway-service/internal/domain/auth"
	rldom "gateway-service/internal/domain/ratelimit"
	"gateway-service/internal/usecase"
)

type fakeRateLimitUsecase struct {
	result rldom.CheckResult
	err    error
}

func (f *fakeRateLimitUsecase) LoadTierConfigs(_ context.Context) error {
	return nil
}

func (f *fakeRateLimitUsecase) StartTierConfigRefresh(_ context.Context, _ time.Duration) {}

func (f *fakeRateLimitUsecase) CheckRequest(_ context.Context, _ authdom.AuthContext) (rldom.CheckResult, error) {
	return f.result, f.err
}

func TestRateLimitMiddlewareReturns429(t *testing.T) {
	app := fiber.New()
	uc := &usecase.Usecase{
		RateLimit: &fakeRateLimitUsecase{
			err: rldom.ErrRateLimitExceeded,
		},
	}
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("auth_context", authdom.AuthContext{ProfileID: "profile001", Tier: "free"})
		return c.Next()
	})
	app.Use(RateLimit(uc))
	app.Get("/", func(c *fiber.Ctx) error { return c.SendStatus(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app test: %v", err)
	}

	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", resp.StatusCode)
	}
	var payload map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if payload["error"] != "rate_limit_exceeded" {
		t.Fatalf("expected rate_limit_exceeded, got %q", payload["error"])
	}
}

func TestRateLimitMiddlewareFailOpenContinues(t *testing.T) {
	app := fiber.New()
	uc := &usecase.Usecase{
		RateLimit: &fakeRateLimitUsecase{
			result: rldom.CheckResult{Allowed: true, FailOpen: true},
		},
	}
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("auth_context", authdom.AuthContext{ProfileID: "profile001", Tier: "pro"})
		return c.Next()
	})
	app.Use(RateLimit(uc))
	app.Get("/", func(c *fiber.Ctx) error { return c.SendStatus(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app test: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestRateLimitMiddlewareReturns500OnUnexpectedError(t *testing.T) {
	app := fiber.New()
	uc := &usecase.Usecase{
		RateLimit: &fakeRateLimitUsecase{
			err: errors.New("boom"),
		},
	}
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("auth_context", authdom.AuthContext{ProfileID: "profile001", Tier: "pro"})
		return c.Next()
	})
	app.Use(RateLimit(uc))
	app.Get("/", func(c *fiber.Ctx) error { return c.SendStatus(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app test: %v", err)
	}

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", resp.StatusCode)
	}
}
