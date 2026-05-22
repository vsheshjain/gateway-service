package auth

import "time"

type APIKey struct {
	ID         string
	ProfileID  string
	KeyHash    string
	KeyPrefix  string
	Status     string
	CreatedAt  time.Time
	ExpiresAt  *time.Time
	LastUsedAt *time.Time
}

type AuthContext struct {
	ProfileID    string
	Tier         string
	Status       string
	Cohorts      []string
	FeatureFlags map[string]bool
}

type CreateAPIKeyRequest struct {
	ProfileID string
	ExpiresAt *time.Time
}

type CreateAPIKeyResponse struct {
	ID        string
	APIKey    string
	KeyPrefix string
}
