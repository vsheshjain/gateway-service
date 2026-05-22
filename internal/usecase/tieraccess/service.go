package tieraccess

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	authdom "gateway-service/internal/domain/auth"
	tadom "gateway-service/internal/domain/tieraccess"
	"gateway-service/internal/repository"
)

type routeMatcher struct {
	template string
	segments []string
}

type policyCache struct {
	byTier       map[string]tadom.TierPolicy
	staticPaths  map[string]struct{}
	dynamicPaths []routeMatcher
	loadedAt     time.Time
}

type Service struct {
	repo *repository.Repository

	mu    sync.RWMutex
	cache policyCache
}

func New(repo *repository.Repository) *Service {
	return &Service{
		repo: repo,
		cache: policyCache{
			byTier:       map[string]tadom.TierPolicy{},
			staticPaths:  map[string]struct{}{},
			dynamicPaths: []routeMatcher{},
		},
	}
}

func (s *Service) LoadPolicies(ctx context.Context) error {
	rows, err := s.repo.TierAccess.ListPolicyRows(ctx)
	if err != nil {
		return fmt.Errorf("load tier policies: %w", err)
	}

	built := policyCache{
		byTier:       map[string]tadom.TierPolicy{},
		staticPaths:  map[string]struct{}{},
		dynamicPaths: []routeMatcher{},
		loadedAt:     time.Now().UTC(),
	}
	seenDynamic := map[string]struct{}{}

	for _, row := range rows {
		tier := normalizeTier(row.TierName)
		method := strings.ToUpper(strings.TrimSpace(row.Method))
		path := normalizePath(row.EndpointPattern)
		endpointKey := routeKey(method, path)

		policy, ok := built.byTier[tier]
		if !ok {
			policy = tadom.TierPolicy{
				TierName:         tier,
				AllowedEndpoints: map[string]struct{}{},
			}
		}
		policy.AllowedEndpoints[endpointKey] = struct{}{}
		built.byTier[tier] = policy

		if isDynamicPath(path) {
			if _, exists := seenDynamic[path]; !exists {
				seenDynamic[path] = struct{}{}
				built.dynamicPaths = append(built.dynamicPaths, routeMatcher{
					template: path,
					segments: splitPath(path),
				})
			}
		} else {
			built.staticPaths[path] = struct{}{}
		}
	}

	s.mu.Lock()
	s.cache = built
	s.mu.Unlock()

	return nil
}

func (s *Service) StartPolicyRefresh(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		return
	}

	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := s.LoadPolicies(ctx); err != nil {
					log.Printf("tier access policy refresh failed: %v", err)
				}
			}
		}
	}()
}

func (s *Service) CheckRequest(ctx context.Context, authCtx authdom.AuthContext, method, path string) (tadom.CheckResult, error) {
	_ = ctx

	tier := normalizeTier(authCtx.Tier)
	profileID := strings.TrimSpace(authCtx.ProfileID)
	if tier == "" || profileID == "" {
		return tadom.CheckResult{}, tadom.ErrTierAccessContextMissing
	}

	method = strings.ToUpper(strings.TrimSpace(method))
	path = normalizePath(path)

	s.mu.RLock()
	cache := s.cache
	s.mu.RUnlock()

	normalizedPath := resolvePath(path, cache.staticPaths, cache.dynamicPaths)
	key := routeKey(method, normalizedPath)

	result := tadom.CheckResult{
		Allowed:   false,
		ProfileID: profileID,
		Tier:      tier,
		Endpoint:  normalizedPath,
	}

	policy, ok := cache.byTier[tier]
	if !ok {
		return result, tadom.ErrTierPolicyNotFound
	}

	if _, allowed := policy.AllowedEndpoints[key]; !allowed {
		return result, tadom.ErrTierAccessDenied
	}

	result.Allowed = true
	return result, nil
}

func IsTierAccessError(err error) bool {
	return errors.Is(err, tadom.ErrTierAccessDenied) ||
		errors.Is(err, tadom.ErrTierPolicyNotFound) ||
		errors.Is(err, tadom.ErrTierAccessContextMissing)
}

func routeKey(method, path string) string {
	return fmt.Sprintf("%s:%s", method, path)
}

func normalizeTier(tier string) string {
	return strings.ToLower(strings.TrimSpace(tier))
}

func normalizePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	path = strings.TrimSuffix(path, "/")
	if path == "" {
		return "/"
	}
	return path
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

func resolvePath(path string, staticPaths map[string]struct{}, dynamicPaths []routeMatcher) string {
	if _, ok := staticPaths[path]; ok {
		return path
	}

	reqSegments := splitPath(path)
	for _, candidate := range dynamicPaths {
		if matchPath(reqSegments, candidate.segments) {
			return candidate.template
		}
	}

	return path
}

func matchPath(request, template []string) bool {
	if len(request) != len(template) {
		return false
	}

	for i := range template {
		t := template[i]
		r := request[i]

		if strings.HasPrefix(t, "{") && strings.HasSuffix(t, "}") {
			if strings.TrimSuffix(strings.TrimPrefix(t, "{"), "}") == "" {
				return false
			}
			continue
		}

		if t != r {
			return false
		}
	}

	return true
}
