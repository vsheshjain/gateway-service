package repository

func BuildDefaultEndpointRoutes(serviceBaseURLs map[string]string) []EndpointRouteModel {
	getURL := func(serviceName string) string {
		if baseURL, ok := serviceBaseURLs[serviceName]; ok && baseURL != "" {
			return baseURL
		}
		return "http://localhost:8090"
	}

	return []EndpointRouteModel{
		{Method: "POST", PublicRoute: "/v1/translate", UpstreamService: "translate-service", UpstreamBaseURL: getURL("translate-service"), UpstreamRoute: "/v1/translate"},
		{Method: "POST", PublicRoute: "/v1/transliterate", UpstreamService: "transliterate-service", UpstreamBaseURL: getURL("transliterate-service"), UpstreamRoute: "/v1/transliterate"},
		{Method: "POST", PublicRoute: "/v1/speech-to-text", UpstreamService: "speech-service", UpstreamBaseURL: getURL("speech-service"), UpstreamRoute: "/v1/speech-to-text"},
		{Method: "POST", PublicRoute: "/v1/text-to-speech", UpstreamService: "speech-service", UpstreamBaseURL: getURL("speech-service"), UpstreamRoute: "/v1/text-to-speech"},
		{Method: "POST", PublicRoute: "/v1/translate/batch", UpstreamService: "translate-service", UpstreamBaseURL: getURL("translate-service"), UpstreamRoute: "/v1/translate/batch"},
		{Method: "POST", PublicRoute: "/v1/speech-to-text-translate", UpstreamService: "speech-service", UpstreamBaseURL: getURL("speech-service"), UpstreamRoute: "/v1/speech-to-text-translate"},
		{Method: "POST", PublicRoute: "/v1/agents/create", UpstreamService: "agents-service", UpstreamBaseURL: getURL("agents-service"), UpstreamRoute: "/v1/agents/create"},
		{Method: "GET", PublicRoute: "/v1/agents/{id}/analytics", UpstreamService: "agents-service", UpstreamBaseURL: getURL("agents-service"), UpstreamRoute: "/v1/agents/{id}/analytics"},
	}
}

