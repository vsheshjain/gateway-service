package server

import (
	"context"
	"io"
	"net/http"
	"testing"

	domaingw "gateway-service/internal/domain/gateway"
	routedom "gateway-service/internal/domain/routes"
	"gateway-service/internal/usecase"
)

type fakeGatewayUsecase struct{}

func (f *fakeGatewayUsecase) LoadRoutes(_ context.Context) error { return nil }
func (f *fakeGatewayUsecase) HandleProxy(_ context.Context, _ domaingw.Request) (domaingw.Response, error) {
	return domaingw.Response{}, nil
}
func (f *fakeGatewayUsecase) RouteCacheStatus() routedom.CacheStatus {
	return routedom.CacheStatus{Loaded: true}
}

func TestHandler(t *testing.T) {
	uc := &usecase.Usecase{Gateway: &fakeGatewayUsecase{}}
	s := New(uc)
	s.RegisterFiberRoutes()

	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatalf("error creating request. Err: %v", err)
	}

	resp, err := s.App.Test(req)
	if err != nil {
		t.Fatalf("error making request to server. Err: %v", err)
	}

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
