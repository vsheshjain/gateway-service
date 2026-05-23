package gateway

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gateway-service/internal/domain"
	domaingw "gateway-service/internal/domain/gateway"
	obsentry "gateway-service/internal/observability/sentry"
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

	resolveStart := time.Now()
	resolveCtx, finishResolve := obsentry.StartSpan(ctx, "gateway.route_resolution", "Resolve route from Postgres")
	defer finishResolve()

	rows, err := s.repo.Routes.List(resolveCtx)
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

	obsentry.SetSpanTags(resolveCtx, map[string]string{
		"route":            normalizedPath,
		"upstream_service": route.UpstreamService,
	})
	obsentry.RecordRouteResolutionLatency(ctx, method, normalizedPath, resolveStart)

	upstreamPath := replacePathParams(route.UpstreamRoute, params)
	finalURL := buildUpstreamURL(route.UpstreamBaseURL, upstreamPath, req.Query)

	proxyStart := time.Now()
	proxyCtx, finishProxy := obsentry.StartSpan(ctx, "gateway.proxy", "Forward request to upstream")
	defer finishProxy()
	obsentry.SetSpanTags(proxyCtx, map[string]string{
		"upstream_url": finalURL,
	})

	upstreamResp, err := s.client.Forward(proxyCtx, domaingw.UpstreamRequest{
		Method:  method,
		URL:     finalURL,
		Headers: sanitizeHeaders(req.Headers),
		Body:    req.Body,
	})
	if err != nil {
		return domaingw.Response{}, fmt.Errorf("%w: %v", domain.ErrUpstreamFailure, err)
	}

	obsentry.SetSpanHTTPStatus(proxyCtx, upstreamResp.StatusCode)
	obsentry.RecordProxyLatency(ctx, method, normalizedPath, upstreamResp.StatusCode, proxyStart)

	return domaingw.Response{
		StatusCode: upstreamResp.StatusCode,
		Headers:    upstreamResp.Headers,
		Body:       upstreamResp.Body,
	}, nil
}
