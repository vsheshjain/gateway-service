package server

import (
	"gateway-service/internal/controller"
	"gateway-service/internal/usecase"
	"github.com/gofiber/fiber/v2"
)

type FiberServer struct {
	*fiber.App

	controller *controller.GatewayController
	usecase    usecase.GatewayUsecase
}

func New(gatewayUsecase usecase.GatewayUsecase) *FiberServer {
	server := &FiberServer{
		App: fiber.New(fiber.Config{
			ServerHeader: "gateway-service",
			AppName:      "gateway-service",
		}),
		usecase:    gatewayUsecase,
		controller: controller.NewGatewayController(gatewayUsecase),
	}

	return server
}
