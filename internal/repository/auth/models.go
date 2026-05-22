package auth

import (
	"time"

	authdom "gateway-service/internal/domain/auth"

	"gorm.io/gorm"
)

type Model struct {
	ID         string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	ProfileID  string    `gorm:"type:char(10);not null;index"`
	KeyHash    string    `gorm:"type:varchar(128);not null;uniqueIndex"`
	KeyPrefix  string    `gorm:"type:varchar(16);not null"`
	Status     string    `gorm:"type:varchar(20);not null;index"`
	CreatedAt  time.Time `gorm:"not null;default:now()"`
	ExpiresAt  *time.Time
	LastUsedAt *time.Time
	DeletedAt  gorm.DeletedAt `gorm:"index"`
}

func (Model) TableName() string {
	return "api_keys"
}

func (m Model) ToDomain() authdom.APIKey {
	return authdom.APIKey{
		ID:         m.ID,
		ProfileID:  m.ProfileID,
		KeyHash:    m.KeyHash,
		KeyPrefix:  m.KeyPrefix,
		Status:     m.Status,
		CreatedAt:  m.CreatedAt,
		ExpiresAt:  m.ExpiresAt,
		LastUsedAt: m.LastUsedAt,
	}
}
