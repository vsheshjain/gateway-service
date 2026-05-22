package ratelimit

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	authdom "gateway-service/internal/domain/auth"
	rldom "gateway-service/internal/domain/ratelimit"
	"gateway-service/internal/repository"
)

type Service struct {
	repo        *repository.Repository
	bucketStore BucketStore

	mu       sync.RWMutex
	byTier   map[string]rldom.TierRateLimit
	loadedAt time.Time
}

func New(repo *repository.Repository, bucketStore BucketStore) *Service {
	return &Service{
		repo:        repo,
		bucketStore: bucketStore,
		byTier:      map[string]rldom.TierRateLimit{},
	}
}

func (s *Service) LoadTierConfigs(ctx context.Context) error {
	rows, err := s.repo.RateLimit.List(ctx)
	if err != nil {
		return fmt.Errorf("load tier configs: %w", err)
	}

	built := make(map[string]rldom.TierRateLimit, len(rows))
	for _, row := range rows {
		item := row.ToDomain()
		tier := strings.ToLower(strings.TrimSpace(item.TierName))
		if tier == "" {
			continue
		}
		built[tier] = item
	}

	s.mu.Lock()
	s.byTier = built
	s.loadedAt = time.Now().UTC()
	s.mu.Unlock()

	return nil
}

func (s *Service) StartTierConfigRefresh(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		return
	}

	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := s.LoadTierConfigs(ctx); err != nil {
					log.Printf("rate limit cache refresh failed: %v", err)
				}
			}
		}
	}()
}

func (s *Service) CheckRequest(ctx context.Context, authCtx authdom.AuthContext) (rldom.CheckResult, error) {
	profileID := strings.TrimSpace(authCtx.ProfileID)
	tier := strings.ToLower(strings.TrimSpace(authCtx.Tier))
	if profileID == "" || tier == "" {
		return rldom.CheckResult{}, rldom.ErrRateLimitContextMissing
	}

	limit, ok := s.tierFor(tier)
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

func (s *Service) tierFor(tier string) (rldom.TierRateLimit, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	limit, ok := s.byTier[tier]
	return limit, ok
}

func IsRateLimitError(err error) bool {
	return errors.Is(err, rldom.ErrRateLimitExceeded) ||
		errors.Is(err, rldom.ErrTierConfigNotFound) ||
		errors.Is(err, rldom.ErrRateLimitContextMissing)
}
