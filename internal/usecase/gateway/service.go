package gateway

import (
	"context"
	"fmt"
	"strings"

	"gateway-service/internal/domain"
	domaingw "gateway-service/internal/domain/gateway"
	"gateway-service/internal/repository"
)

type Service struct {
	repo   *repository.Repository
	client UpstreamClient
}

func New(repo *repository.Repository, client UpstreamClient) *Service {
	return &Service{
		repo:   repo,
		client: client,
	}
}

func (s *Service) HandleProxy(ctx context.Context, req domaingw.Request) (domaingw.Response, error) {
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	path := normalizeTemplatePath(req.Path)

	rows, err := s.repo.Routes.List(ctx)
	if err != nil {
		return domaingw.Response{}, fmt.Errorf("load routes from repository: %w", err)
	}

	index := buildRouteIndex(rows)

	normalizedPath, params, found := resolveNormalizedPath(path, index.staticPaths, index.dynamicPathRoutes)
	if !found {
		return domaingw.Response{}, domain.ErrRouteNotFound
	}

	if _, ok := index.methodsByPath[normalizedPath][method]; !ok {
		return domaingw.Response{}, domain.ErrMethodNotAllowed
	}

	route, ok := index.routesByKey[routeCacheKey(method, normalizedPath)]
	if !ok {
		return domaingw.Response{}, domain.ErrRouteNotFound
	}

	upstreamPath := replacePathParams(route.UpstreamRoute, params)
	finalURL := buildUpstreamURL(route.UpstreamBaseURL, upstreamPath, req.Query)

	upstreamResp, err := s.client.Forward(ctx, domaingw.UpstreamRequest{
		Method:  method,
		URL:     finalURL,
		Headers: sanitizeHeaders(req.Headers),
		Body:    req.Body,
	})
	if err != nil {
		return domaingw.Response{}, fmt.Errorf("%w: %v", domain.ErrUpstreamFailure, err)
	}

	return domaingw.Response{
		StatusCode: upstreamResp.StatusCode,
		Headers:    upstreamResp.Headers,
		Body:       upstreamResp.Body,
	}, nil
}
