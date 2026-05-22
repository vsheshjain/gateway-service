package featuregate

import (
	"context"
	"errors"
	"testing"

	authdom "gateway-service/internal/domain/auth"
	fgdom "gateway-service/internal/domain/featuregate"
	"gateway-service/internal/repository"
	fgrepo "gateway-service/internal/repository/featuregate"
)

type fakeFeatureGateRepository struct {
	vars []fgdom.ConfigVariable
}

func (f *fakeFeatureGateRepository) ListConfigSnapshot(_ context.Context) ([]fgdom.ConfigVariable, error) {
	return f.vars, nil
}

func (f *fakeFeatureGateRepository) Seed(_ context.Context, _ []fgrepo.SeedBundle) error {
	return nil
}

func TestCheckRequestAllowedWhenNoRouteBinding(t *testing.T) {
	svc := New(&repository.Repository{
		FeatureGate: &fakeFeatureGateRepository{
			vars: []fgdom.ConfigVariable{},
		},
	})

	if err := svc.LoadConfigs(context.Background()); err != nil {
		t.Fatalf("load configs: %v", err)
	}

	result, err := svc.CheckRequest(context.Background(), authdom.AuthContext{
		ProfileID: "profile001",
		Tier:      "free",
		Cohorts:   []string{"under_18"},
	}, "POST", "/v1/translate")
	if err != nil {
		t.Fatalf("check request: %v", err)
	}
	if !result.Allowed {
		t.Fatalf("expected allowed for unbound route")
	}
}

func TestCheckRequestDeniedForUnder18OnAgentsCreate(t *testing.T) {
	svc := New(&repository.Repository{
		FeatureGate: &fakeFeatureGateRepository{
			vars: []fgdom.ConfigVariable{
				{
					Key:          "block_inference_for_users",
					DefaultValue: 0,
					Rules: []fgdom.Rule{
						{
							Priority: 100,
							Value:    1,
							Filter: fgdom.Filter{
								Inclusions: fgdom.RuleCriteria{Cohorts: []string{"under_18"}},
							},
						},
					},
				},
			},
		},
	})

	if err := svc.LoadConfigs(context.Background()); err != nil {
		t.Fatalf("load configs: %v", err)
	}

	_, err := svc.CheckRequest(context.Background(), authdom.AuthContext{
		ProfileID: "profile002",
		Tier:      "free",
		Cohorts:   []string{"under_18"},
	}, "POST", "/v1/agents/create")
	if !errors.Is(err, fgdom.ErrFeatureGateDenied) {
		t.Fatalf("expected ErrFeatureGateDenied, got=%v", err)
	}
}

func TestCheckRequestVIPOverrideAllowsAgentsCreate(t *testing.T) {
	svc := New(&repository.Repository{
		FeatureGate: &fakeFeatureGateRepository{
			vars: []fgdom.ConfigVariable{
				{
					Key:          "block_inference_for_users",
					DefaultValue: 0,
					Rules: []fgdom.Rule{
						{
							Priority: 200,
							Value:    0,
							Filter: fgdom.Filter{
								Inclusions: fgdom.RuleCriteria{ProfileIDs: []string{"profile001"}},
							},
						},
						{
							Priority: 100,
							Value:    1,
							Filter: fgdom.Filter{
								Inclusions: fgdom.RuleCriteria{Cohorts: []string{"under_18"}},
							},
						},
					},
				},
			},
		},
	})

	if err := svc.LoadConfigs(context.Background()); err != nil {
		t.Fatalf("load configs: %v", err)
	}

	result, err := svc.CheckRequest(context.Background(), authdom.AuthContext{
		ProfileID: "profile001",
		Tier:      "free",
		Cohorts:   []string{"under_18"},
	}, "POST", "/v1/agents/create")
	if err != nil {
		t.Fatalf("check request: %v", err)
	}
	if !result.Allowed {
		t.Fatalf("expected VIP override to allow request")
	}
}

func TestCheckRequestSpeechDisabledCohort(t *testing.T) {
	svc := New(&repository.Repository{
		FeatureGate: &fakeFeatureGateRepository{
			vars: []fgdom.ConfigVariable{
				{
					Key:          "speech_to_text_enabled",
					DefaultValue: 1,
					Rules: []fgdom.Rule{
						{
							Priority: 100,
							Value:    0,
							Filter: fgdom.Filter{
								Inclusions: fgdom.RuleCriteria{Cohorts: []string{"speech_disabled"}},
							},
						},
					},
				},
			},
		},
	})

	if err := svc.LoadConfigs(context.Background()); err != nil {
		t.Fatalf("load configs: %v", err)
	}

	_, err := svc.CheckRequest(context.Background(), authdom.AuthContext{
		ProfileID: "profile002",
		Tier:      "free",
		Cohorts:   []string{"speech_disabled"},
	}, "POST", "/v1/speech-to-text")
	if !errors.Is(err, fgdom.ErrFeatureGateDenied) {
		t.Fatalf("expected ErrFeatureGateDenied, got=%v", err)
	}
}

func TestResolveDynamicGatePath(t *testing.T) {
	path := resolveGatePath("GET", "/v1/agents/abc/analytics")
	if path != "/v1/agents/{id}/analytics" {
		t.Fatalf("expected dynamic template path, got=%s", path)
	}
}
