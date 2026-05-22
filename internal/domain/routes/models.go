package routes

import "time"

// EndpointRoute defines how a public API endpoint maps to an upstream service.
type EndpointRoute struct {
	Method          string
	PublicRoute     string
	UpstreamService string
	UpstreamBaseURL string
	UpstreamRoute   string
}

// CacheStatus provides visibility into the route cache lifecycle.
type CacheStatus struct {
	Loaded      bool
	RouteCount  int
	LastRefresh time.Time
}
