package gateway

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"gateway-service/internal/domain"
	domaingw "gateway-service/internal/domain/gateway"
	routedom "gateway-service/internal/domain/routes"
	"gateway-service/internal/repository"
)

type routeMatcher struct {
	template string
	segments []string
}

type routeCache struct {
	routesByKey       map[string]routedom.EndpointRoute
	methodsByPath     map[string]map[string]struct{}
	staticPaths       map[string]struct{}
	dynamicPathRoutes []routeMatcher
	status            routedom.CacheStatus
}

type Service struct {
	repo   *repository.Repository
	client UpstreamClient

	mu    sync.RWMutex
	cache routeCache
}

func New(repo *repository.Repository, client UpstreamClient) *Service {
	return &Service{
		repo:   repo,
		client: client,
		cache: routeCache{
			routesByKey:       map[string]routedom.EndpointRoute{},
			methodsByPath:     map[string]map[string]struct{}{},
			staticPaths:       map[string]struct{}{},
			dynamicPathRoutes: []routeMatcher{},
			status:            routedom.CacheStatus{},
		},
	}
}

func (s *Service) LoadRoutes(ctx context.Context) error {
	rows, err := s.repo.Routes.List(ctx)
	if err != nil {
		return fmt.Errorf("load routes from repository: %w", err)
	}

	built := routeCache{
		routesByKey:       make(map[string]routedom.EndpointRoute, len(rows)),
		methodsByPath:     make(map[string]map[string]struct{}, len(rows)),
		staticPaths:       make(map[string]struct{}, len(rows)),
		dynamicPathRoutes: make([]routeMatcher, 0, len(rows)),
	}

	seenDynamic := map[string]struct{}{}

	for _, row := range rows {
		route := row.ToDomain()
		normPath := normalizeTemplatePath(route.PublicRoute)
		method := strings.ToUpper(strings.TrimSpace(route.Method))
		key := routeCacheKey(method, normPath)

		route.Method = method
		route.PublicRoute = normPath
		built.routesByKey[key] = route

		if _, ok := built.methodsByPath[normPath]; !ok {
			built.methodsByPath[normPath] = map[string]struct{}{}
		}
		built.methodsByPath[normPath][method] = struct{}{}

		if isDynamicPath(normPath) {
			if _, exists := seenDynamic[normPath]; !exists {
				seenDynamic[normPath] = struct{}{}
				built.dynamicPathRoutes = append(built.dynamicPathRoutes, routeMatcher{
					template: normPath,
					segments: splitPath(normPath),
				})
			}
			continue
		}

		built.staticPaths[normPath] = struct{}{}
	}

	built.status = routedom.CacheStatus{
		Loaded:      true,
		RouteCount:  len(rows),
		LastRefresh: time.Now().UTC(),
	}

	s.mu.Lock()
	s.cache = built
	s.mu.Unlock()

	return nil
}

func (s *Service) HandleProxy(ctx context.Context, req domaingw.Request) (domaingw.Response, error) {
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	path := normalizeTemplatePath(req.Path)

	s.mu.RLock()
	cache := s.cache
	s.mu.RUnlock()

	normalizedPath, params, found := resolveNormalizedPath(path, cache.staticPaths, cache.dynamicPathRoutes)
	if !found {
		return domaingw.Response{}, domain.ErrRouteNotFound
	}

	if _, ok := cache.methodsByPath[normalizedPath][method]; !ok {
		return domaingw.Response{}, domain.ErrMethodNotAllowed
	}

	route, ok := cache.routesByKey[routeCacheKey(method, normalizedPath)]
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

func (s *Service) RouteCacheStatus() routedom.CacheStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cache.status
}
