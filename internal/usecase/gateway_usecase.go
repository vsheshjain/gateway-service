package usecase

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"gateway-service/internal/domain"
	"gateway-service/internal/repository"
)

type UpstreamClient interface {
	Forward(ctx context.Context, req domain.UpstreamRequest) (domain.UpstreamResponse, error)
}

type GatewayUsecase interface {
	LoadRoutes(ctx context.Context) error
	HandleProxy(ctx context.Context, req domain.GatewayRequest) (domain.GatewayResponse, error)
	RouteCacheStatus() domain.RouteCacheStatus
}

type routeMatcher struct {
	template string
	segments []string
}

type routeCache struct {
	routesByKey       map[string]domain.EndpointRoute
	methodsByPath     map[string]map[string]struct{}
	staticPaths       map[string]struct{}
	dynamicPathRoutes []routeMatcher
	status            domain.RouteCacheStatus
}

type GatewayService struct {
	repo   repository.RouteRepository
	client UpstreamClient

	mu    sync.RWMutex
	cache routeCache
}

func NewGatewayService(repo repository.RouteRepository, client UpstreamClient) *GatewayService {
	return &GatewayService{
		repo:   repo,
		client: client,
		cache: routeCache{
			routesByKey:       map[string]domain.EndpointRoute{},
			methodsByPath:     map[string]map[string]struct{}{},
			staticPaths:       map[string]struct{}{},
			dynamicPathRoutes: []routeMatcher{},
			status:            domain.RouteCacheStatus{},
		},
	}
}

func (g *GatewayService) LoadRoutes(ctx context.Context) error {
	rows, err := g.repo.ListEndpointRoutes(ctx)
	if err != nil {
		return fmt.Errorf("load routes from repository: %w", err)
	}

	built := routeCache{
		routesByKey:       make(map[string]domain.EndpointRoute, len(rows)),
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

	built.status = domain.RouteCacheStatus{
		Loaded:      true,
		RouteCount:  len(rows),
		LastRefresh: time.Now().UTC(),
	}

	g.mu.Lock()
	g.cache = built
	g.mu.Unlock()

	return nil
}

func (g *GatewayService) HandleProxy(ctx context.Context, req domain.GatewayRequest) (domain.GatewayResponse, error) {
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	path := normalizeTemplatePath(req.Path)

	g.mu.RLock()
	cache := g.cache
	g.mu.RUnlock()

	normalizedPath, params, found := resolveNormalizedPath(path, cache.staticPaths, cache.dynamicPathRoutes)
	if !found {
		return domain.GatewayResponse{}, domain.ErrRouteNotFound
	}

	if _, ok := cache.methodsByPath[normalizedPath][method]; !ok {
		return domain.GatewayResponse{}, domain.ErrMethodNotAllowed
	}

	route, ok := cache.routesByKey[routeCacheKey(method, normalizedPath)]
	if !ok {
		return domain.GatewayResponse{}, domain.ErrRouteNotFound
	}

	upstreamPath := replacePathParams(route.UpstreamRoute, params)
	finalURL := buildUpstreamURL(route.UpstreamBaseURL, upstreamPath, req.Query)

	upstreamResp, err := g.client.Forward(ctx, domain.UpstreamRequest{
		Method:  method,
		URL:     finalURL,
		Headers: sanitizeHeaders(req.Headers),
		Body:    req.Body,
	})
	if err != nil {
		return domain.GatewayResponse{}, fmt.Errorf("%w: %v", domain.ErrUpstreamFailure, err)
	}

	return domain.GatewayResponse{
		StatusCode: upstreamResp.StatusCode,
		Headers:    upstreamResp.Headers,
		Body:       upstreamResp.Body,
	}, nil
}

func (g *GatewayService) RouteCacheStatus() domain.RouteCacheStatus {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.cache.status
}

func routeCacheKey(method, path string) string {
	return fmt.Sprintf("%s:%s", method, path)
}

func normalizeTemplatePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return "/"
	}

	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	trimmed := strings.TrimSuffix(path, "/")
	if trimmed == "" {
		return "/"
	}

	return trimmed
}

func splitPath(path string) []string {
	if path == "/" {
		return []string{"/"}
	}
	return strings.Split(strings.Trim(path, "/"), "/")
}

func isDynamicPath(path string) bool {
	return strings.Contains(path, "{") && strings.Contains(path, "}")
}

func resolveNormalizedPath(path string, staticPaths map[string]struct{}, dynamic []routeMatcher) (string, map[string]string, bool) {
	if _, ok := staticPaths[path]; ok {
		return path, map[string]string{}, true
	}

	reqSegments := splitPath(path)
	for _, candidate := range dynamic {
		params, matched := matchSegments(reqSegments, candidate.segments)
		if !matched {
			continue
		}
		return candidate.template, params, true
	}

	return "", nil, false
}

func matchSegments(request, template []string) (map[string]string, bool) {
	if len(request) != len(template) {
		return nil, false
	}

	params := map[string]string{}
	for i := range template {
		t := template[i]
		r := request[i]

		if strings.HasPrefix(t, "{") && strings.HasSuffix(t, "}") {
			key := strings.TrimSuffix(strings.TrimPrefix(t, "{"), "}")
			if key == "" {
				return nil, false
			}
			params[key] = r
			continue
		}

		if t != r {
			return nil, false
		}
	}

	return params, true
}

func replacePathParams(path string, params map[string]string) string {
	result := path
	for key, value := range params {
		result = strings.ReplaceAll(result, "{"+key+"}", value)
	}
	return result
}

func buildUpstreamURL(baseURL, path string, query map[string]string) string {
	path = normalizeTemplatePath(path)
	baseURL = strings.TrimSuffix(baseURL, "/")

	parsed, err := url.Parse(baseURL + path)
	if err != nil {
		return baseURL + path
	}

	values := parsed.Query()
	for key, value := range query {
		values.Set(key, value)
	}
	parsed.RawQuery = values.Encode()

	return parsed.String()
}

func sanitizeHeaders(headers map[string]string) map[string]string {
	out := make(map[string]string, len(headers))
	for key, value := range headers {
		lower := strings.ToLower(key)
		if lower == "host" || lower == "content-length" {
			continue
		}
		out[key] = value
	}
	return out
}
