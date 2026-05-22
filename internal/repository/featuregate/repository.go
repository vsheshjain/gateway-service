package featuregate

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	fgdom "gateway-service/internal/domain/featuregate"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	ListConfigSnapshot(ctx context.Context) ([]fgdom.ConfigVariable, error)
	Seed(ctx context.Context, items []SeedBundle) error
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

func (r *repository) ListConfigSnapshot(ctx context.Context) ([]fgdom.ConfigVariable, error) {
	var rows []ConfigSnapshotRow
	err := r.db.WithContext(ctx).
		Table("config_variables cv").
		Select(`
			cv.key,
			cv.default_value,
			cv.description,
			r.id as rule_id,
			r.priority,
			r.value as rule_value,
			r.filter
		`).
		Joins("LEFT JOIN config_variable_rules r ON r.config_variable_id = cv.id").
		Order("cv.key asc, r.priority desc").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	return rowToDomain(rows)
}

func (r *repository) Seed(ctx context.Context, items []SeedBundle) error {
	if len(items) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()

		for _, item := range items {
			variable := VariableModel{
				Key:          strings.TrimSpace(item.Key),
				DefaultValue: item.DefaultValue,
				Description:  strings.TrimSpace(item.Description),
				UpdatedAt:    now,
			}

			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "key"}},
				DoUpdates: clause.AssignmentColumns([]string{"default_value", "description", "updated_at"}),
			}).Create(&variable).Error; err != nil {
				return err
			}

			var stored VariableModel
			if err := tx.Where("key = ?", variable.Key).First(&stored).Error; err != nil {
				return err
			}

			for _, rule := range item.Rules {
				filterBytes, err := json.Marshal(rule.Filter)
				if err != nil {
					return fmt.Errorf("marshal filter for %s: %w", variable.Key, err)
				}

				row := RuleModel{
					ConfigVariableID: stored.ID,
					Priority:         rule.Priority,
					Value:            rule.Value,
					Filter:           filterBytes,
					UpdatedAt:        now,
				}

				if err := tx.Clauses(clause.OnConflict{
					Columns: []clause.Column{
						{Name: "config_variable_id"},
						{Name: "priority"},
					},
					DoUpdates: clause.AssignmentColumns([]string{"value", "filter", "updated_at"}),
				}).Create(&row).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
}
