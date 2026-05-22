package server

import (
	"github.com/gofiber/fiber/v2"

	"gateway-service/internal/database"
)

type FiberServer struct {
	*fiber.App

	db database.Service
}

func New() *FiberServer {
	server := &FiberServer{
		App: fiber.New(fiber.Config{
			ServerHeader: "gateway-service",
			AppName:      "gateway-service",
		}),

		db: database.New(),
	}

	return server
}
