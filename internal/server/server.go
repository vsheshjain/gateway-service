package server

import (
	"github.com/gofiber/fiber/v2"

	"gateway-service/internal/controller"
	"gateway-service/internal/usecase"
)

type FiberServer struct {
	*fiber.App

	uc         *usecase.Usecase
	controller *controller.GatewayController
}

func New(uc *usecase.Usecase) *FiberServer {
	server := &FiberServer{
		App: fiber.New(fiber.Config{
			ServerHeader: "gateway-service",
			AppName:      "gateway-service",
		}),
		uc:         uc,
		controller: controller.NewGatewayController(uc),
	}

	return server
}
