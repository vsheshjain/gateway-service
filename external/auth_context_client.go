package external

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	authdom "gateway-service/internal/domain/auth"
	obsentry "gateway-service/internal/observability/sentry"
)

type HTTPAuthContextClient struct {
	baseURL string
	client  *http.Client
}

func NewHTTPAuthContextClient(baseURL string, timeout time.Duration) *HTTPAuthContextClient {
	return &HTTPAuthContextClient{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		client: &http.Client{
			Timeout:   timeout,
			Transport: obsentry.NewHTTPTransport(http.DefaultTransport),
		},
	}
}

func (h *HTTPAuthContextClient) FetchAuthContext(ctx context.Context, profileID string) (authdom.AuthContext, error) {
	url := fmt.Sprintf("%s/v1/user/profile/%s", h.baseURL, profileID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return authdom.AuthContext{}, err
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return authdom.AuthContext{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return authdom.AuthContext{}, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	var payload struct {
		ProfileID    string          `json:"profile_id"`
		Tier         string          `json:"tier"`
		Status       string          `json:"status"`
		Cohorts      []string        `json:"cohorts"`
		FeatureFlags map[string]bool `json:"feature_flags"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return authdom.AuthContext{}, err
	}

	return authdom.AuthContext{
		ProfileID:    payload.ProfileID,
		Tier:         payload.Tier,
		Status:       payload.Status,
		Cohorts:      payload.Cohorts,
		FeatureFlags: payload.FeatureFlags,
	}, nil
}
