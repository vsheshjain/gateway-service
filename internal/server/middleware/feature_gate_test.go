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
	fgdom "gateway-service/internal/domain/featuregate"
	"gateway-service/internal/usecase"
)

type fakeFeatureGateUsecase struct {
	result fgdom.CheckResult
	err    error
}

func (f *fakeFeatureGateUsecase) LoadConfigs(_ context.Context) error {
	return nil
}

func (f *fakeFeatureGateUsecase) StartConfigRefresh(_ context.Context, _ time.Duration) {}

func (f *fakeFeatureGateUsecase) CheckRequest(_ context.Context, _ authdom.AuthContext, _, _ string) (fgdom.CheckResult, error) {
	return f.result, f.err
}

func TestFeatureGateMiddlewareReturns403(t *testing.T) {
	app := fiber.New()
	uc := &usecase.Usecase{
		FeatureGate: &fakeFeatureGateUsecase{
			err: fgdom.ErrFeatureGateDenied,
		},
	}

	app.Use(func(c *fiber.Ctx) error {
		c.Locals("auth_context", authdom.AuthContext{
			ProfileID: "profile001",
			Tier:      "free",
			Cohorts:   []string{"under_18"},
		})
		return c.Next()
	})
	app.Use(FeatureGate(uc))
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
	if payload["error"] != "feature_gate_denied" {
		t.Fatalf("expected feature_gate_denied, got %q", payload["error"])
	}
}

func TestFeatureGateMiddlewarePassesWhenAllowed(t *testing.T) {
	app := fiber.New()
	uc := &usecase.Usecase{
		FeatureGate: &fakeFeatureGateUsecase{
			result: fgdom.CheckResult{Allowed: true},
		},
	}

	app.Use(func(c *fiber.Ctx) error {
		c.Locals("auth_context", authdom.AuthContext{ProfileID: "profile001", Tier: "free"})
		return c.Next()
	})
	app.Use(FeatureGate(uc))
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

func TestFeatureGateMiddlewareReturns500OnUnexpectedError(t *testing.T) {
	app := fiber.New()
	uc := &usecase.Usecase{
		FeatureGate: &fakeFeatureGateUsecase{
			err: errors.New("boom"),
		},
	}

	app.Use(func(c *fiber.Ctx) error {
		c.Locals("auth_context", authdom.AuthContext{ProfileID: "profile001", Tier: "free"})
		return c.Next()
	})
	app.Use(FeatureGate(uc))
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
