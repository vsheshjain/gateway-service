package routes

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Repository defines persistence operations for endpoint_routes.
type Repository interface {
	List(ctx context.Context) ([]Model, error)
	Seed(ctx context.Context, items []Model) error
}

type repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) (Repository, error) {
	if db == nil {
		return nil, fmt.Errorf("gorm db is nil")
	}
	return &repository{db: db}, nil
}

func (r *repository) Seed(ctx context.Context, items []Model) error {
	for i := range items {
		items[i].Method = strings.ToUpper(strings.TrimSpace(items[i].Method))
		items[i].PublicRoute = strings.TrimSpace(items[i].PublicRoute)
		items[i].UpstreamService = strings.TrimSpace(items[i].UpstreamService)
		items[i].UpstreamBaseURL = strings.TrimSpace(items[i].UpstreamBaseURL)
		items[i].UpstreamRoute = strings.TrimSpace(items[i].UpstreamRoute)
	}

	if len(items) == 0 {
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
	}).Create(&items).Error
	if err != nil {
		return fmt.Errorf("seed endpoint routes: %w", err)
	}

	return nil
}

func (r *repository) List(ctx context.Context) ([]Model, error) {
	var rows []Model
	if err := r.db.WithContext(ctx).
		Order("method asc").
		Order("public_route asc").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list endpoint routes: %w", err)
	}
	return rows, nil
}
