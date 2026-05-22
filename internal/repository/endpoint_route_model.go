package repository

import (
	"time"

	"gateway-service/internal/domain"
)

// EndpointRouteModel mirrors endpoint_routes table shape.
type EndpointRouteModel struct {
	ID              string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Method          string    `gorm:"type:varchar(10);not null;index:idx_method_public_route,unique"`
	PublicRoute     string    `gorm:"type:varchar(255);not null;index:idx_method_public_route,unique"`
	UpstreamService string    `gorm:"type:varchar(255);not null"`
	UpstreamBaseURL string    `gorm:"type:varchar(1024);not null"`
	UpstreamRoute   string    `gorm:"type:varchar(255);not null"`
	CreatedAt       time.Time `gorm:"not null;default:now()"`
	UpdatedAt       time.Time `gorm:"not null;default:now()"`
}

func (m EndpointRouteModel) ToDomain() domain.EndpointRoute {
	return domain.EndpointRoute{
		Method:          m.Method,
		PublicRoute:     m.PublicRoute,
		UpstreamService: m.UpstreamService,
		UpstreamBaseURL: m.UpstreamBaseURL,
		UpstreamRoute:   m.UpstreamRoute,
	}
}

func (EndpointRouteModel) TableName() string {
	return "endpoint_routes"
}
