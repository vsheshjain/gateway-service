package tieraccess

import (
	"context"
	"errors"
	"testing"

	authdom "gateway-service/internal/domain/auth"
	tadom "gateway-service/internal/domain/tieraccess"
	"gateway-service/internal/repository"
	tarepo "gateway-service/internal/repository/tieraccess"
)

type fakeTierAccessRepository struct {
	rows []tarepo.PolicyRow
}

func (f *fakeTierAccessRepository) ListPolicyRows(_ context.Context) ([]tarepo.PolicyRow, error) {
	return f.rows, nil
}

func (f *fakeTierAccessRepository) Seed(_ context.Context, _ []tarepo.SeedItem) error {
	return nil
}

func TestCheckRequestAllowedForStaticRoute(t *testing.T) {
	svc := New(&repository.Repository{
		TierAccess: &fakeTierAccessRepository{
			rows: []tarepo.PolicyRow{
				{TierName: "pro", Method: "POST", EndpointPattern: "/v1/translate"},
			},
		},
	})

	if err := svc.LoadPolicies(context.Background()); err != nil {
		t.Fatalf("load policies: %v", err)
	}

	result, err := svc.CheckRequest(context.Background(), authdom.AuthContext{
		ProfileID: "profile001",
		Tier:      "pro",
	}, "POST", "/v1/translate")
	if err != nil {
		t.Fatalf("check request: %v", err)
	}
	if !result.Allowed {
		t.Fatalf("expected allowed=true")
	}
}

func TestCheckRequestDenied(t *testing.T) {
	svc := New(&repository.Repository{
		TierAccess: &fakeTierAccessRepository{
			rows: []tarepo.PolicyRow{
				{TierName: "free", Method: "POST", EndpointPattern: "/v1/translate"},
			},
		},
	})

	if err := svc.LoadPolicies(context.Background()); err != nil {
		t.Fatalf("load policies: %v", err)
	}

	_, err := svc.CheckRequest(context.Background(), authdom.AuthContext{
		ProfileID: "profile001",
		Tier:      "free",
	}, "POST", "/v1/speech-to-text")
	if !errors.Is(err, tadom.ErrTierAccessDenied) {
		t.Fatalf("expected ErrTierAccessDenied, got=%v", err)
	}
}

func TestCheckRequestNormalizesDynamicPath(t *testing.T) {
	svc := New(&repository.Repository{
		TierAccess: &fakeTierAccessRepository{
			rows: []tarepo.PolicyRow{
				{TierName: "enterprise", Method: "GET", EndpointPattern: "/v1/agents/{id}/analytics"},
			},
		},
	})

	if err := svc.LoadPolicies(context.Background()); err != nil {
		t.Fatalf("load policies: %v", err)
	}

	result, err := svc.CheckRequest(context.Background(), authdom.AuthContext{
		ProfileID: "profile001",
		Tier:      "enterprise",
	}, "GET", "/v1/agents/123/analytics")
	if err != nil {
		t.Fatalf("check request: %v", err)
	}
	if !result.Allowed {
		t.Fatalf("expected allowed=true")
	}
	if result.Endpoint != "/v1/agents/{id}/analytics" {
		t.Fatalf("expected normalized dynamic endpoint, got=%s", result.Endpoint)
	}
}

func TestCheckRequestMissingTierPolicy(t *testing.T) {
	svc := New(&repository.Repository{
		TierAccess: &fakeTierAccessRepository{
			rows: []tarepo.PolicyRow{
				{TierName: "pro", Method: "POST", EndpointPattern: "/v1/translate"},
			},
		},
	})

	if err := svc.LoadPolicies(context.Background()); err != nil {
		t.Fatalf("load policies: %v", err)
	}

	_, err := svc.CheckRequest(context.Background(), authdom.AuthContext{
		ProfileID: "profile001",
		Tier:      "enterprise",
	}, "POST", "/v1/translate")
	if !errors.Is(err, tadom.ErrTierPolicyNotFound) {
		t.Fatalf("expected ErrTierPolicyNotFound, got=%v", err)
	}
}
