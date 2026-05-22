package tieraccess

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	ListPolicyRows(ctx context.Context) ([]PolicyRow, error)
	Seed(ctx context.Context, items []SeedItem) error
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

func (r *repository) ListPolicyRows(ctx context.Context) ([]PolicyRow, error) {
	var rows []PolicyRow
	if err := r.db.WithContext(ctx).
		Table("tier_endpoint_permissions p").
		Select("t.tier_name, p.method, p.endpoint_pattern").
		Joins("JOIN tiers t ON t.id = p.tier_id").
		Order("t.tier_name asc, p.method asc, p.endpoint_pattern asc").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *repository) Seed(ctx context.Context, items []SeedItem) error {
	if len(items) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()

		tiersByName := map[string]TierModel{}
		tiersToCreate := make([]TierModel, 0, len(items))

		for _, item := range items {
			tierName := normalizeTier(item.TierName)
			if tierName == "" {
				continue
			}
			if _, ok := tiersByName[tierName]; ok {
				continue
			}

			row := TierModel{
				TierName:  tierName,
				UpdatedAt: now,
			}
			tiersByName[tierName] = row
			tiersToCreate = append(tiersToCreate, row)
		}

		if len(tiersToCreate) > 0 {
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "tier_name"}},
				DoUpdates: clause.AssignmentColumns([]string{"updated_at"}),
			}).Create(&tiersToCreate).Error; err != nil {
				return err
			}
		}

		var allTiers []TierModel
		if err := tx.Find(&allTiers).Error; err != nil {
			return err
		}

		tierIDByName := make(map[string]string, len(allTiers))
		for _, tier := range allTiers {
			tierIDByName[normalizeTier(tier.TierName)] = tier.ID
		}

		permsToCreate := make([]PermissionModel, 0, len(items))
		for _, item := range items {
			tierName := normalizeTier(item.TierName)
			tierID, ok := tierIDByName[tierName]
			if !ok || tierID == "" {
				continue
			}

			permsToCreate = append(permsToCreate, PermissionModel{
				TierID:          tierID,
				Method:          strings.ToUpper(strings.TrimSpace(item.Method)),
				EndpointPattern: normalizePath(item.EndpointPattern),
				UpdatedAt:       now,
			})
		}

		if len(permsToCreate) == 0 {
			return nil
		}

		return tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "tier_id"},
				{Name: "method"},
				{Name: "endpoint_pattern"},
			},
			DoUpdates: clause.AssignmentColumns([]string{"updated_at"}),
		}).Create(&permsToCreate).Error
	})
}

func normalizeTier(tier string) string {
	return strings.ToLower(strings.TrimSpace(tier))
}

func normalizePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	path = strings.TrimSuffix(path, "/")
	if path == "" {
		return "/"
	}
	return path
}
