package domain

import "time"

// EndpointRoute defines how a public API endpoint maps to an upstream service.
type EndpointRoute struct {
	Method          string
	PublicRoute     string
	UpstreamService string
	UpstreamBaseURL string
	UpstreamRoute   string
}

// RouteCacheStatus provides visibility into the route cache lifecycle.
type RouteCacheStatus struct {
	Loaded      bool
	RouteCount  int
	LastRefresh time.Time
}
