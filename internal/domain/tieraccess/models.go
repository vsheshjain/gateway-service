package tieraccess

import "time"

type Tier struct {
	ID        string
	TierName  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type TierEndpointPermission struct {
	ID              string
	TierID          string
	Method          string
	EndpointPattern string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type TierPolicy struct {
	TierName         string
	AllowedEndpoints map[string]struct{}
}

type CheckResult struct {
	Allowed   bool
	ProfileID string
	Tier      string
	Endpoint  string
}
