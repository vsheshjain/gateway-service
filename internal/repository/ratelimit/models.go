package ratelimit

import (
	"time"

	rldom "gateway-service/internal/domain/ratelimit"
)

type Model struct {
	ID                  string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	TierName            string    `gorm:"type:varchar(50);not null;uniqueIndex"`
	BucketCapacity      int       `gorm:"not null"`
	RefillRatePerSecond float64   `gorm:"type:decimal(10,4);not null"`
	CreatedAt           time.Time `gorm:"not null;default:now()"`
	UpdatedAt           time.Time `gorm:"not null;default:now()"`
}

func (Model) TableName() string {
	return "tier_rate_limits"
}

func (m Model) ToDomain() rldom.TierRateLimit {
	return rldom.TierRateLimit{
		ID:                  m.ID,
		TierName:            m.TierName,
		BucketCapacity:      m.BucketCapacity,
		RefillRatePerSecond: m.RefillRatePerSecond,
		CreatedAt:           m.CreatedAt,
		UpdatedAt:           m.UpdatedAt,
	}
}
