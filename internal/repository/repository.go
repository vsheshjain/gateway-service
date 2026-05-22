package repository

import (
	"fmt"

	"gateway-service/internal/repository/auth"
	"gateway-service/internal/repository/ratelimit"
	"gateway-service/internal/repository/routes"

	"gorm.io/gorm"
)

// RoutesRepository is the persistence contract for endpoint route mappings.
type RoutesRepository = routes.Repository
type AuthRepository = auth.Repository
type RateLimitRepository = ratelimit.Repository

// Repository is the parent repository container for all table repositories.
type Repository struct {
	Routes    RoutesRepository
	Auth      AuthRepository
	RateLimit RateLimitRepository
}

// New creates the master repository with all sub-repositories wired in.
func New(db *gorm.DB) (*Repository, error) {
	routesRepo, err := routes.New(db)
	if err != nil {
		return nil, fmt.Errorf("init routes repository: %w", err)
	}
	authRepo, err := auth.New(db)
	if err != nil {
		return nil, fmt.Errorf("init auth repository: %w", err)
	}
	rateLimitRepo, err := ratelimit.New(db)
	if err != nil {
		return nil, fmt.Errorf("init rate limit repository: %w", err)
	}

	return &Repository{
		Routes:    routesRepo,
		Auth:      authRepo,
		RateLimit: rateLimitRepo,
	}, nil
}
