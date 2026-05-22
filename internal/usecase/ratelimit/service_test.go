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
)

type fakeRateLimitRepository struct {
	items []rlrepo.Model
}

func (f *fakeRateLimitRepository) List(_ context.Context) ([]rlrepo.Model, error) {
	return f.items, nil
}

func (f *fakeRateLimitRepository) FindByTier(_ context.Context, _ string) (*rlrepo.Model, error) {
	return nil, errors.New("not implemented")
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
				items: []rlrepo.Model{
					{TierName: "pro", BucketCapacity: 200, RefillRatePerSecond: 3},
				},
			},
		},
		&fakeBucketStore{
			decision: rldom.BucketDecision{Allowed: true, RemainingTokens: 42},
		},
	)

	if err := svc.LoadTierConfigs(context.Background()); err != nil {
		t.Fatalf("load tier configs: %v", err)
	}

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
				items: []rlrepo.Model{
					{TierName: "free", BucketCapacity: 20, RefillRatePerSecond: 0.33},
				},
			},
		},
		&fakeBucketStore{
			decision: rldom.BucketDecision{Allowed: false, RemainingTokens: 0},
		},
	)

	if err := svc.LoadTierConfigs(context.Background()); err != nil {
		t.Fatalf("load tier configs: %v", err)
	}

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
				items: []rlrepo.Model{
					{TierName: "pro", BucketCapacity: 200, RefillRatePerSecond: 3},
				},
			},
		},
		&fakeBucketStore{err: errors.New("redis unavailable")},
	)

	if err := svc.LoadTierConfigs(context.Background()); err != nil {
		t.Fatalf("load tier configs: %v", err)
	}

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
