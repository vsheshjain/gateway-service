package repository

import "context"

type RouteRepository interface {
	ListEndpointRoutes(ctx context.Context) ([]EndpointRouteModel, error)
	SeedEndpointRoutes(ctx context.Context, routes []EndpointRouteModel) error
}
