package gateway

import (
	"context"

	domaingw "gateway-service/internal/domain/gateway"
	routedom "gateway-service/internal/domain/routes"
)

// UpstreamClient forwards requests to backend services.
type UpstreamClient interface {
	Forward(ctx context.Context, req domaingw.UpstreamRequest) (domaingw.UpstreamResponse, error)
}

// Usecase defines gateway business operations.
type Usecase interface {
	LoadRoutes(ctx context.Context) error
	HandleProxy(ctx context.Context, req domaingw.Request) (domaingw.Response, error)
	RouteCacheStatus() routedom.CacheStatus
}
