package external

import (
	"context"
	"encoding/json"
	"net/http"

	domaingw "gateway-service/internal/domain/gateway"
)

type StubUpstreamClient struct{}

func NewStubUpstreamClient() *StubUpstreamClient {
	return &StubUpstreamClient{}
}

func (s *StubUpstreamClient) Forward(_ context.Context, req domaingw.UpstreamRequest) (domaingw.UpstreamResponse, error) {
	payload := map[string]any{
		"mode":   "stub",
		"method": req.Method,
		"url":    req.URL,
	}

	body, _ := json.Marshal(payload)

	return domaingw.UpstreamResponse{
		StatusCode: http.StatusOK,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: body,
	}, nil
}
