package auth

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	FindByHash(ctx context.Context, keyHash string) (*Model, error)
	Create(ctx context.Context, item Model) (*Model, error)
	List(ctx context.Context, limit int) ([]Model, error)
	Revoke(ctx context.Context, id string) error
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

func (r *repository) FindByHash(ctx context.Context, keyHash string) (*Model, error) {
	var row Model
	err := r.db.WithContext(ctx).
		Where("key_hash = ?", strings.TrimSpace(keyHash)).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *repository) Create(ctx context.Context, item Model) (*Model, error) {
	if err := r.db.WithContext(ctx).Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *repository) List(ctx context.Context, limit int) ([]Model, error) {
	if limit <= 0 {
		limit = 50
	}

	var rows []Model
	if err := r.db.WithContext(ctx).
		Order("created_at desc").
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *repository) Revoke(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&Model{}).
		Where("id = ?", strings.TrimSpace(id)).
		Updates(map[string]any{
			"status": "revoked",
		}).Error
}

func (r *repository) Seed(ctx context.Context, items []Model) error {
	if len(items) == 0 {
		return nil
	}
	for i := range items {
		items[i].Status = strings.ToLower(strings.TrimSpace(items[i].Status))
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "key_hash"},
		},
		DoUpdates: clause.AssignmentColumns([]string{
			"profile_id",
			"key_prefix",
			"status",
			"expires_at",
		}),
	}).Create(&items).Error
}
