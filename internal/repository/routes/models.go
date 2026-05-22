package routes

import (
	"time"

	routedom "gateway-service/internal/domain/routes"
)

// Model mirrors the endpoint_routes table.
type Model struct {
	ID              string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Method          string    `gorm:"type:varchar(10);not null;index:idx_method_public_route,unique"`
	PublicRoute     string    `gorm:"type:varchar(255);not null;index:idx_method_public_route,unique"`
	UpstreamService string    `gorm:"type:varchar(255);not null"`
	UpstreamBaseURL string    `gorm:"type:varchar(1024);not null"`
	UpstreamRoute   string    `gorm:"type:varchar(255);not null"`
	CreatedAt       time.Time `gorm:"not null;default:now()"`
	UpdatedAt       time.Time `gorm:"not null;default:now()"`
}

func (Model) TableName() string {
	return "endpoint_routes"
}

func (m Model) ToDomain() routedom.EndpointRoute {
	return routedom.EndpointRoute{
		Method:          m.Method,
		PublicRoute:     m.PublicRoute,
		UpstreamService: m.UpstreamService,
		UpstreamBaseURL: m.UpstreamBaseURL,
		UpstreamRoute:   m.UpstreamRoute,
	}
}
