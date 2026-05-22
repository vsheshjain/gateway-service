package ratelimit

import "time"

type TierRateLimit struct {
	ID                  string
	TierName            string
	BucketCapacity      int
	RefillRatePerSecond float64
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type BucketDecision struct {
	Allowed         bool
	RemainingTokens float64
}

type CheckResult struct {
	Allowed         bool
	RemainingTokens float64
	ProfileID       string
	Tier            string
	FailOpen        bool
}
