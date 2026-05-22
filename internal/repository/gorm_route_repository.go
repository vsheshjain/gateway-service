package repository

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GormRouteRepository struct {
	db *gorm.DB
}

func NewGormRouteRepository(db *gorm.DB) (*GormRouteRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("gorm db is nil")
	}

	return &GormRouteRepository{db: db}, nil
}

func (r *GormRouteRepository) SeedEndpointRoutes(ctx context.Context, routes []EndpointRouteModel) error {
	for i := range routes {
		routes[i].Method = strings.ToUpper(strings.TrimSpace(routes[i].Method))
		routes[i].PublicRoute = strings.TrimSpace(routes[i].PublicRoute)
		routes[i].UpstreamService = strings.TrimSpace(routes[i].UpstreamService)
		routes[i].UpstreamBaseURL = strings.TrimSpace(routes[i].UpstreamBaseURL)
		routes[i].UpstreamRoute = strings.TrimSpace(routes[i].UpstreamRoute)
	}

	if len(routes) == 0 {
		return nil
	}

	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "method"},
			{Name: "public_route"},
		},
		DoUpdates: clause.AssignmentColumns([]string{
			"upstream_service",
			"upstream_base_url",
			"upstream_route",
			"updated_at",
		}),
	}).Create(&routes).Error
	if err != nil {
		return fmt.Errorf("seed endpoint routes: %w", err)
	}

	return nil
}

func (r *GormRouteRepository) ListEndpointRoutes(ctx context.Context) ([]EndpointRouteModel, error) {
	var rows []EndpointRouteModel
	if err := r.db.WithContext(ctx).
		Order("method asc").
		Order("public_route asc").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list endpoint routes: %w", err)
	}
	return rows, nil
}
