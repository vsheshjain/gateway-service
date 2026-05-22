package ratelimit

import (
	"context"
	"time"

	authdom "gateway-service/internal/domain/auth"
	rldom "gateway-service/internal/domain/ratelimit"
)

type BucketStore interface {
	ConsumeToken(
		ctx context.Context,
		profileID string,
		tier string,
		capacity int,
		refillRatePerSecond float64,
		now time.Time,
	) (rldom.BucketDecision, error)
}

type Usecase interface {
	LoadTierConfigs(ctx context.Context) error
	StartTierConfigRefresh(ctx context.Context, interval time.Duration)
	CheckRequest(ctx context.Context, authCtx authdom.AuthContext) (rldom.CheckResult, error)
}
