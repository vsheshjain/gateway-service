package usecase

import (
	"gateway-service/internal/repository"
	"gateway-service/internal/usecase/auth"
	"gateway-service/internal/usecase/gateway"
	"gateway-service/internal/usecase/featuregate"
	"gateway-service/internal/usecase/ratelimit"
	"gateway-service/internal/usecase/tieraccess"
)

// GatewayUsecase is the application contract for request proxying.
type GatewayUsecase = gateway.Usecase

// UpstreamClient forwards requests to backend services.
type UpstreamClient = gateway.UpstreamClient
type AuthContextClient = auth.AuthContextClient
type AuthUsecase = auth.Usecase
type RateLimitBucketStore = ratelimit.BucketStore
type RateLimitUsecase = ratelimit.Usecase
type TierAccessUsecase = tieraccess.Usecase
type FeatureGateUsecase = featuregate.Usecase

// Usecase is the parent usecase container for all feature usecases.
type Usecase struct {
	Gateway     GatewayUsecase
	Auth        AuthUsecase
	RateLimit   RateLimitUsecase
	TierAccess  TierAccessUsecase
	FeatureGate FeatureGateUsecase
}

// New creates the master usecase with all sub-usecases wired in.
func New(
	repo *repository.Repository,
	upstreamClient UpstreamClient,
	authContextClient AuthContextClient,
	rateLimitBucketStore RateLimitBucketStore,
) *Usecase {
	return &Usecase{
		Gateway:     gateway.New(repo, upstreamClient),
		Auth:        auth.New(repo, authContextClient),
		RateLimit:   ratelimit.New(repo, rateLimitBucketStore),
		TierAccess:  tieraccess.New(repo),
		FeatureGate: featuregate.New(repo),
	}
}
