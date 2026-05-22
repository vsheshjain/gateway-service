package usecase

import (
	"gateway-service/internal/repository"
	"gateway-service/internal/usecase/gateway"
)

// GatewayUsecase is the application contract for request proxying.
type GatewayUsecase = gateway.Usecase

// UpstreamClient forwards requests to backend services.
type UpstreamClient = gateway.UpstreamClient

// Usecase is the parent usecase container for all feature usecases.
type Usecase struct {
	Gateway GatewayUsecase
}

// New creates the master usecase with all sub-usecases wired in.
func New(repo *repository.Repository, client UpstreamClient) *Usecase {
	return &Usecase{
		Gateway: gateway.New(repo, client),
	}
}
