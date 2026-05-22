package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v2"
	_ "github.com/joho/godotenv/autoload"
)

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
	app.Post("/v1/translate", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"service": "translate-service", "endpoint": "/v1/translate", "status": "ok"})
	})
	app.Post("/v1/transliterate", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"service": "transliterate-service", "endpoint": "/v1/transliterate", "status": "ok"})
	})
	app.Post("/v1/speech-to-text", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"service": "speech-service", "endpoint": "/v1/speech-to-text", "status": "ok"})
	})
	app.Post("/v1/text-to-speech", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"service": "speech-service", "endpoint": "/v1/text-to-speech", "status": "ok"})
	})
	app.Post("/v1/translate/batch", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"service": "translate-service", "endpoint": "/v1/translate/batch", "status": "ok"})
	})
	app.Post("/v1/speech-to-text-translate", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"service": "speech-service", "endpoint": "/v1/speech-to-text-translate", "status": "ok"})
	})
	app.Post("/v1/agents/create", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"service": "agents-service", "endpoint": "/v1/agents/create", "status": "ok"})
	})
	app.Get("/v1/agents/:id/analytics", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"service":  "agents-service",
			"endpoint": "/v1/agents/{id}/analytics",
			"id":       c.Params("id"),
			"status":   "ok",
		})
	})
	app.Get("/v1/user/profile/:profile_id", func(c *fiber.Ctx) error {
		profileID := c.Params("profile_id")
		cohorts := []string{"under_18"}
		if profileID == "profile002" {
			cohorts = []string{"under_18"}
		} else if profileID == "profile001" {
			cohorts = []string{"under_18"}
		}

		return c.JSON(fiber.Map{
			"profile_id": profileID,
			"tier":       "pro",
			"status":     "active",
			"cohorts":    cohorts,
			"feature_flags": fiber.Map{
				"speech_to_text_enabled": true,
			},
		})
	})
}
