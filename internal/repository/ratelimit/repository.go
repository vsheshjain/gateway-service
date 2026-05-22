package ratelimit

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	List(ctx context.Context) ([]Model, error)
	FindByTier(ctx context.Context, tier string) (*Model, error)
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

func (r *repository) List(ctx context.Context) ([]Model, error) {
	var rows []Model
	if err := r.db.WithContext(ctx).
		Order("tier_name asc").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *repository) FindByTier(ctx context.Context, tier string) (*Model, error) {
	var row Model
	if err := r.db.WithContext(ctx).
		Where("tier_name = ?", strings.ToLower(strings.TrimSpace(tier))).
		First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *repository) Seed(ctx context.Context, items []Model) error {
	if len(items) == 0 {
		return nil
	}

	now := time.Now().UTC()
	for i := range items {
		items[i].TierName = strings.ToLower(strings.TrimSpace(items[i].TierName))
		items[i].UpdatedAt = now
	}

	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "tier_name"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"bucket_capacity",
			"refill_rate_per_second",
			"updated_at",
		}),
	}).Create(&items).Error
}
