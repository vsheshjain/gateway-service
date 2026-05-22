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
	tadom "gateway-service/internal/domain/tieraccess"
	"gateway-service/internal/usecase"
)

type fakeTierAccessUsecase struct {
	result tadom.CheckResult
	err    error
}

func (f *fakeTierAccessUsecase) LoadPolicies(_ context.Context) error {
	return nil
}

func (f *fakeTierAccessUsecase) StartPolicyRefresh(_ context.Context, _ time.Duration) {}

func (f *fakeTierAccessUsecase) CheckRequest(_ context.Context, _ authdom.AuthContext, _, _ string) (tadom.CheckResult, error) {
	return f.result, f.err
}

func TestTierAccessMiddlewareReturns403(t *testing.T) {
	app := fiber.New()
	uc := &usecase.Usecase{
		TierAccess: &fakeTierAccessUsecase{
			err: tadom.ErrTierAccessDenied,
		},
	}

	app.Use(func(c *fiber.Ctx) error {
		c.Locals("auth_context", authdom.AuthContext{ProfileID: "profile001", Tier: "free"})
		return c.Next()
	})
	app.Use(TierAccess(uc))
	app.Get("/", func(c *fiber.Ctx) error { return c.SendStatus(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app test: %v", err)
	}

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}

	var payload map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if payload["error"] != "tier_access_denied" {
		t.Fatalf("expected tier_access_denied, got %q", payload["error"])
	}
}

func TestTierAccessMiddlewarePassesWhenAllowed(t *testing.T) {
	app := fiber.New()
	uc := &usecase.Usecase{
		TierAccess: &fakeTierAccessUsecase{
			result: tadom.CheckResult{Allowed: true},
		},
	}

	app.Use(func(c *fiber.Ctx) error {
		c.Locals("auth_context", authdom.AuthContext{ProfileID: "profile001", Tier: "pro"})
		return c.Next()
	})
	app.Use(TierAccess(uc))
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

func TestTierAccessMiddlewareReturns500OnUnexpectedError(t *testing.T) {
	app := fiber.New()
	uc := &usecase.Usecase{
		TierAccess: &fakeTierAccessUsecase{
			err: errors.New("boom"),
		},
	}

	app.Use(func(c *fiber.Ctx) error {
		c.Locals("auth_context", authdom.AuthContext{ProfileID: "profile001", Tier: "pro"})
		return c.Next()
	})
	app.Use(TierAccess(uc))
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
