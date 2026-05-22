package repository

import (
	"fmt"

	"gateway-service/internal/repository/auth"
	"gateway-service/internal/repository/routes"

	"gorm.io/gorm"
)

// RoutesRepository is the persistence contract for endpoint route mappings.
type RoutesRepository = routes.Repository
type AuthRepository = auth.Repository

// Repository is the parent repository container for all table repositories.
type Repository struct {
	Routes RoutesRepository
	Auth   AuthRepository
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

	return &Repository{
		Routes: routesRepo,
		Auth:   authRepo,
	}, nil
}
