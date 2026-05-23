package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v2"
	_ "github.com/joho/godotenv/autoload"
)

type profileSpec struct {
	ProfileID string
	Tier      string
	Cohorts   []string
	Notes     string
}

func main() {
	app := fiber.New(fiber.Config{
		AppName: "gateway-mock-backends",
	})

	registerRoutes(app)

	port := 8090
	if p := os.Getenv("MOCK_BACKENDS_PORT"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil {
			port = parsed
		}
	}

	log.Printf("mock backends listening on :%d", port)
	if err := app.Listen(fmt.Sprintf(":%d", port)); err != nil {
		log.Fatalf("mock backend server failed: %v", err)
	}
}

func registerRoutes(app *fiber.App) {
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"service": "mock-backends", "status": "up"})
	})

	app.Get("/_mock/personas", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"description": "Profiles used by gateway manual tests (see gateway-service/README.md).",
			"personas":    allPersonas(),
		})
	})

	app.Post("/v1/translate", upstreamHandler("translate-service", "/v1/translate"))
	app.Post("/v1/transliterate", upstreamHandler("transliterate-service", "/v1/transliterate"))
	app.Post("/v1/speech-to-text", upstreamHandler("speech-service", "/v1/speech-to-text"))
	app.Post("/v1/text-to-speech", upstreamHandler("speech-service", "/v1/text-to-speech"))
	app.Post("/v1/translate/batch", upstreamHandler("translate-service", "/v1/translate/batch"))
	app.Post("/v1/speech-to-text-translate", upstreamHandler("speech-service", "/v1/speech-to-text-translate"))
	app.Post("/v1/agents/create", upstreamHandler("agents-service", "/v1/agents/create"))
	app.Get("/v1/agents/:id/analytics", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"service":  "agents-service",
			"endpoint": "/v1/agents/{id}/analytics",
			"id":       c.Params("id"),
			"status":   "ok",
		})
	})

	app.Get("/v1/user/profile/:profile_id", func(c *fiber.Ctx) error {
		spec := profileFor(c.Params("profile_id"))
		return c.JSON(fiber.Map{
			"profile_id": spec.ProfileID,
			"tier":       spec.Tier,
			"status":     "active",
			"cohorts":    spec.Cohorts,
			"feature_flags": fiber.Map{
				"speech_to_text_enabled": true,
			},
		})
	})
}

func upstreamHandler(service, endpoint string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"service":  service,
			"endpoint": endpoint,
			"status":   "ok",
		})
	}
}

func allPersonas() []profileSpec {
	return []profileSpec{
		profileFor("profile001"),
		profileFor("profile002"),
		profileFor("profile003"),
	}
}

func profileFor(profileID string) profileSpec {
	switch profileID {
	case "profile001":
		tier := "free"
		if override := os.Getenv("MOCK_PROFILE001_TIER"); override != "" {
			tier = override
		}
		return profileSpec{
			ProfileID: "profile001",
			Tier:      tier,
			Cohorts:   []string{"under_18"},
			Notes:     "API key sk_live_demo_key_1. Free tier + under_18 cohort. Use MOCK_PROFILE001_TIER=enterprise for VIP feature-gate override test.",
		}
	case "profile002":
		return profileSpec{
			ProfileID: "profile002",
			Tier:      "pro",
			Cohorts:   []string{"speech_disabled"},
			Notes:     "API key sk_live_demo_key_2. Pro tier; speech routes blocked by feature gate.",
		}
	case "profile003":
		return profileSpec{
			ProfileID: "profile003",
			Tier:      "enterprise",
			Cohorts:   []string{"under_18"},
			Notes:     "API key sk_live_demo_key_3. Enterprise tier; agent routes blocked by feature gate (under_18).",
		}
	default:
		return profileSpec{
			ProfileID: profileID,
			Tier:      "free",
			Cohorts:   []string{},
			Notes:     "Unknown profile; defaults to free tier with no cohorts.",
		}
	}
}
