package ratelimit

import (
	"context"
	"errors"
	"testing"
	"time"

	authdom "gateway-service/internal/domain/auth"
	rldom "gateway-service/internal/domain/ratelimit"
	"gateway-service/internal/repository"
	rlrepo "gateway-service/internal/repository/ratelimit"

	"gorm.io/gorm"
)

type fakeRateLimitRepository struct {
	byTier map[string]rlrepo.Model
}

func (f *fakeRateLimitRepository) List(_ context.Context) ([]rlrepo.Model, error) {
	items := make([]rlrepo.Model, 0, len(f.byTier))
	for _, item := range f.byTier {
		items = append(items, item)
	}
	return items, nil
}

func (f *fakeRateLimitRepository) FindByTier(_ context.Context, tier string) (*rlrepo.Model, error) {
	item, ok := f.byTier[tier]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return &item, nil
}

func (f *fakeRateLimitRepository) Seed(_ context.Context, _ []rlrepo.Model) error {
	return nil
}

type fakeBucketStore struct {
	decision rldom.BucketDecision
	err      error
}

func (f *fakeBucketStore) ConsumeToken(
	_ context.Context,
	_ string,
	_ string,
	_ int,
	_ float64,
	_ time.Time,
) (rldom.BucketDecision, error) {
	if f.err != nil {
		return rldom.BucketDecision{}, f.err
	}
	return f.decision, nil
}

func TestCheckRequestAllowed(t *testing.T) {
	svc := New(
		&repository.Repository{
			RateLimit: &fakeRateLimitRepository{
				byTier: map[string]rlrepo.Model{
					"pro": {TierName: "pro", BucketCapacity: 200, RefillRatePerSecond: 3},
				},
			},
		},
		&fakeBucketStore{
			decision: rldom.BucketDecision{Allowed: true, RemainingTokens: 42},
		},
	)

	result, err := svc.CheckRequest(context.Background(), authdom.AuthContext{
		ProfileID: "profile001",
		Tier:      "pro",
	})
	if err != nil {
		t.Fatalf("check request: %v", err)
	}
	if !result.Allowed {
		t.Fatalf("expected allowed=true")
	}
	if result.RemainingTokens != 42 {
		t.Fatalf("expected remaining_tokens=42, got=%v", result.RemainingTokens)
	}
}

func TestCheckRequestBlocked(t *testing.T) {
	svc := New(
		&repository.Repository{
			RateLimit: &fakeRateLimitRepository{
				byTier: map[string]rlrepo.Model{
					"free": {TierName: "free", BucketCapacity: 20, RefillRatePerSecond: 0.33},
				},
			},
		},
		&fakeBucketStore{
			decision: rldom.BucketDecision{Allowed: false, RemainingTokens: 0},
		},
	)

	_, err := svc.CheckRequest(context.Background(), authdom.AuthContext{
		ProfileID: "profile001",
		Tier:      "free",
	})
	if !errors.Is(err, rldom.ErrRateLimitExceeded) {
		t.Fatalf("expected ErrRateLimitExceeded, got=%v", err)
	}
}

func TestCheckRequestFailOpenOnStoreError(t *testing.T) {
	svc := New(
		&repository.Repository{
			RateLimit: &fakeRateLimitRepository{
				byTier: map[string]rlrepo.Model{
					"pro": {TierName: "pro", BucketCapacity: 200, RefillRatePerSecond: 3},
				},
			},
		},
		&fakeBucketStore{err: errors.New("redis unavailable")},
	)

	result, err := svc.CheckRequest(context.Background(), authdom.AuthContext{
		ProfileID: "profile001",
		Tier:      "pro",
	})
	if err != nil {
		t.Fatalf("expected fail-open nil error, got=%v", err)
	}
	if !result.Allowed || !result.FailOpen {
		t.Fatalf("expected fail-open allowed response, got=%+v", result)
	}
}
