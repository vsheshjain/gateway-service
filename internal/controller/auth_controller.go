package controller

import (
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"

	authdom "gateway-service/internal/domain/auth"
	"gateway-service/internal/usecase"
)

type AuthController struct {
	uc *usecase.Usecase
}

func NewAuthController(uc *usecase.Usecase) *AuthController {
	return &AuthController{uc: uc}
}

func (a *AuthController) RegisterRoutes(group fiber.Router) {
	group.Post("/keys", a.CreateAPIKey)
	group.Get("/keys", a.ListAPIKeys)
	group.Post("/keys/:id/revoke", a.RevokeAPIKey)
}

func (a *AuthController) CreateAPIKey(c *fiber.Ctx) error {
	var req authdom.CreateAPIKeyRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "bad_request",
			"message": "Invalid request body.",
		})
	}

	resp, err := a.uc.Auth.CreateAPIKey(c.UserContext(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "auth_admin_error",
			"message": err.Error(),
		})
	}
	return c.Status(http.StatusCreated).JSON(resp)
}

func (a *AuthController) ListAPIKeys(c *fiber.Ctx) error {
	limit := 50
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error":   "bad_request",
				"message": "limit must be a positive integer",
			})
		}
		limit = parsed
	}

	rows, err := a.uc.Auth.ListAPIKeys(c.UserContext(), limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "auth_admin_error",
			"message": "Unable to list API keys.",
		})
	}
	return c.JSON(rows)
}

func (a *AuthController) RevokeAPIKey(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := a.uc.Auth.RevokeAPIKey(c.UserContext(), id); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "auth_admin_error",
			"message": err.Error(),
		})
	}
	return c.JSON(fiber.Map{
		"status": "revoked",
		"id":     id,
	})
}
