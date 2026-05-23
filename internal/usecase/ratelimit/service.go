package ratelimit

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	authdom "gateway-service/internal/domain/auth"
	rldom "gateway-service/internal/domain/ratelimit"
	"gateway-service/internal/repository"

	"gorm.io/gorm"
)

type Service struct {
	repo        *repository.Repository
	bucketStore BucketStore
}

func New(repo *repository.Repository, bucketStore BucketStore) *Service {
	return &Service{
		repo:        repo,
		bucketStore: bucketStore,
	}
}

func (s *Service) CheckRequest(ctx context.Context, authCtx authdom.AuthContext) (rldom.CheckResult, error) {
	profileID := strings.TrimSpace(authCtx.ProfileID)
	tier := strings.ToLower(strings.TrimSpace(authCtx.Tier))
	if profileID == "" || tier == "" {
		return rldom.CheckResult{}, rldom.ErrRateLimitContextMissing
	}

	limit, ok, err := s.tierFor(ctx, tier)
	if err != nil {
		return rldom.CheckResult{}, fmt.Errorf("load tier rate limit: %w", err)
	}
	if !ok {
		return rldom.CheckResult{
			ProfileID: profileID,
			Tier:      tier,
		}, rldom.ErrTierConfigNotFound
	}

	decision, err := s.bucketStore.ConsumeToken(
		ctx,
		profileID,
		tier,
		limit.BucketCapacity,
		limit.RefillRatePerSecond,
		time.Now().UTC(),
	)
	if err != nil {
		log.Printf("rate limiter fail-open profile_id=%s tier=%s err=%v", profileID, tier, err)
		return rldom.CheckResult{
			Allowed:         true,
			FailOpen:        true,
			ProfileID:       profileID,
			Tier:            tier,
			RemainingTokens: 0,
		}, nil
	}

	result := rldom.CheckResult{
		Allowed:         decision.Allowed,
		RemainingTokens: decision.RemainingTokens,
		ProfileID:       profileID,
		Tier:            tier,
	}

	if !decision.Allowed {
		return result, rldom.ErrRateLimitExceeded
	}
	return result, nil
}

func (s *Service) tierFor(ctx context.Context, tier string) (rldom.TierRateLimit, bool, error) {
	row, err := s.repo.RateLimit.FindByTier(ctx, tier)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return rldom.TierRateLimit{}, false, nil
		}
		return rldom.TierRateLimit{}, false, err
	}
	return row.ToDomain(), true, nil
}

func IsRateLimitError(err error) bool {
	return errors.Is(err, rldom.ErrRateLimitExceeded) ||
		errors.Is(err, rldom.ErrTierConfigNotFound) ||
		errors.Is(err, rldom.ErrRateLimitContextMissing)
}
