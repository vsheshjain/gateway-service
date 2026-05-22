package server

import (
	"context"
	"gateway-service/internal/domain"
	"io"
	"net/http"
	"testing"
)

type fakeGatewayUsecase struct{}

func (f *fakeGatewayUsecase) LoadRoutes(_ context.Context) error { return nil }
func (f *fakeGatewayUsecase) HandleProxy(_ context.Context, _ domain.GatewayRequest) (domain.GatewayResponse, error) {
	return domain.GatewayResponse{}, nil
}
func (f *fakeGatewayUsecase) RouteCacheStatus() domain.RouteCacheStatus {
	return domain.RouteCacheStatus{Loaded: true}
}

func TestHandler(t *testing.T) {
	s := New(&fakeGatewayUsecase{})
	s.RegisterFiberRoutes()

	// Create a test HTTP request
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatalf("error creating request. Err: %v", err)
	}
	// Perform the request
	resp, err := s.App.Test(req)
	if err != nil {
		t.Fatalf("error making request to server. Err: %v", err)
	}
	// Your test assertions...
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status OK; got %v", resp.Status)
	}
	expected := "{\"service\":\"gateway-service\",\"status\":\"up\"}"
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("error reading response body. Err: %v", err)
	}
	if expected != string(body) {
		t.Errorf("expected response body to be %v; got %v", expected, string(body))
	}
}
