package tieraccess

type SeedItem struct {
	TierName        string
	Method          string
	EndpointPattern string
}

func DefaultSeed() []SeedItem {
	return []SeedItem{
		{TierName: "free", Method: "POST", EndpointPattern: "/v1/translate"},
		{TierName: "free", Method: "POST", EndpointPattern: "/v1/transliterate"},

		{TierName: "pro", Method: "POST", EndpointPattern: "/v1/translate"},
		{TierName: "pro", Method: "POST", EndpointPattern: "/v1/transliterate"},
		{TierName: "pro", Method: "POST", EndpointPattern: "/v1/speech-to-text"},
		{TierName: "pro", Method: "POST", EndpointPattern: "/v1/text-to-speech"},
		{TierName: "pro", Method: "POST", EndpointPattern: "/v1/translate/batch"},

		{TierName: "enterprise", Method: "POST", EndpointPattern: "/v1/translate"},
		{TierName: "enterprise", Method: "POST", EndpointPattern: "/v1/transliterate"},
		{TierName: "enterprise", Method: "POST", EndpointPattern: "/v1/speech-to-text"},
		{TierName: "enterprise", Method: "POST", EndpointPattern: "/v1/text-to-speech"},
		{TierName: "enterprise", Method: "POST", EndpointPattern: "/v1/translate/batch"},
		{TierName: "enterprise", Method: "POST", EndpointPattern: "/v1/speech-to-text-translate"},
		{TierName: "enterprise", Method: "POST", EndpointPattern: "/v1/agents/create"},
		{TierName: "enterprise", Method: "GET", EndpointPattern: "/v1/agents/{id}/analytics"},
	}
}
