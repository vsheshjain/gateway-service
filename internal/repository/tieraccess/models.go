package tieraccess

import (
	"time"

	tadom "gateway-service/internal/domain/tieraccess"
)

type TierModel struct {
	ID        string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	TierName  string    `gorm:"type:varchar(50);not null;uniqueIndex"`
	CreatedAt time.Time `gorm:"not null;default:now()"`
	UpdatedAt time.Time `gorm:"not null;default:now()"`
}

func (TierModel) TableName() string {
	return "tiers"
}

func (m TierModel) ToDomain() tadom.Tier {
	return tadom.Tier{
		ID:        m.ID,
		TierName:  m.TierName,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

type PermissionModel struct {
	ID              string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	TierID          string    `gorm:"type:uuid;not null;index:idx_tier_method_endpoint,unique"`
	Method          string    `gorm:"type:varchar(10);not null;index:idx_tier_method_endpoint,unique"`
	EndpointPattern string    `gorm:"type:varchar(255);not null;index:idx_tier_method_endpoint,unique"`
	CreatedAt       time.Time `gorm:"not null;default:now()"`
	UpdatedAt       time.Time `gorm:"not null;default:now()"`
}

func (PermissionModel) TableName() string {
	return "tier_endpoint_permissions"
}

func (m PermissionModel) ToDomain() tadom.TierEndpointPermission {
	return tadom.TierEndpointPermission{
		ID:              m.ID,
		TierID:          m.TierID,
		Method:          m.Method,
		EndpointPattern: m.EndpointPattern,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}

type PolicyRow struct {
	TierName        string
	Method          string
	EndpointPattern string
}
