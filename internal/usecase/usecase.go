package usecase

import (
	"gateway-service/internal/repository"
	"gateway-service/internal/usecase/auth"
	"gateway-service/internal/usecase/gateway"
)

// GatewayUsecase is the application contract for request proxying.
type GatewayUsecase = gateway.Usecase

// UpstreamClient forwards requests to backend services.
type UpstreamClient = gateway.UpstreamClient
type AuthContextClient = auth.AuthContextClient
type AuthUsecase = auth.Usecase

// Usecase is the parent usecase container for all feature usecases.
type Usecase struct {
	Gateway GatewayUsecase
	Auth    AuthUsecase
}

// New creates the master usecase with all sub-usecases wired in.
func New(repo *repository.Repository, upstreamClient UpstreamClient, authContextClient AuthContextClient) *Usecase {
	return &Usecase{
		Gateway: gateway.New(repo, upstreamClient),
		Auth:    auth.New(repo, authContextClient),
	}
}
