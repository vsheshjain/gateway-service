package gateway

import (
	"fmt"
	"net/url"
	"strings"

	routedom "gateway-service/internal/domain/routes"
	routesrepo "gateway-service/internal/repository/routes"
)

type routeMatcher struct {
	template string
	segments []string
}

type routeIndex struct {
	routesByKey       map[string]routedom.EndpointRoute
	methodsByPath     map[string]map[string]struct{}
	staticPaths       map[string]struct{}
	dynamicPathRoutes []routeMatcher
}

func buildRouteIndex(rows []routesrepo.Model) routeIndex {
	built := routeIndex{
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

	return built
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
