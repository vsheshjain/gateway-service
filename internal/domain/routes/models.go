package routes

// EndpointRoute defines how a public API endpoint maps to an upstream service.
type EndpointRoute struct {
	Method          string
	PublicRoute     string
	UpstreamService string
	UpstreamBaseURL string
	UpstreamRoute   string
}
