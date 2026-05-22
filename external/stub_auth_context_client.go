package external

import (
	"context"

	authdom "gateway-service/internal/domain/auth"
)

type StubAuthContextClient struct{}

func NewStubAuthContextClient() *StubAuthContextClient {
	return &StubAuthContextClient{}
}

func (s *StubAuthContextClient) FetchAuthContext(_ context.Context, profileID string) (authdom.AuthContext, error) {
	return authdom.AuthContext{
		ProfileID: profileID,
		Tier:      "pro",
		Status:    "active",
		Cohorts:   []string{"under_18"},
		FeatureFlags: map[string]bool{
			"speech_to_text_enabled": true,
		},
	}, nil
}
