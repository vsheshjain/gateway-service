package featuregate

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	authdom "gateway-service/internal/domain/auth"
	fgdom "gateway-service/internal/domain/featuregate"
	"gateway-service/internal/repository"
)

type denyMode int

const (
	denyWhenEqualsOne denyMode = iota
	denyWhenEqualsZero
)

type routeGate struct {
	configKey string
	denyMode  denyMode
}

type configCache struct {
	byKey    map[string]fgdom.ConfigVariable
	loadedAt time.Time
}

type Service struct {
	repo *repository.Repository

	mu    sync.RWMutex
	cache configCache
}

func New(repo *repository.Repository) *Service {
	return &Service{
		repo: repo,
		cache: configCache{
			byKey: map[string]fgdom.ConfigVariable{},
		},
	}
}

func (s *Service) LoadConfigs(ctx context.Context) error {
	vars, err := s.repo.FeatureGate.ListConfigSnapshot(ctx)
	if err != nil {
		return fmt.Errorf("load feature gate configs: %w", err)
	}

	built := configCache{
		byKey:    make(map[string]fgdom.ConfigVariable, len(vars)),
		loadedAt: time.Now().UTC(),
	}

	for _, cv := range vars {
		cv.Rules = sortRules(cv.Rules)
		built.byKey[cv.Key] = cv
	}

	s.mu.Lock()
	s.cache = built
	s.mu.Unlock()

	return nil
}

func (s *Service) StartConfigRefresh(ctx context.Context, interval time.Duration) {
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
				if err := s.LoadConfigs(ctx); err != nil {
					log.Printf("feature gate cache refresh failed: %v", err)
				}
			}
		}
	}()
}

func (s *Service) CheckRequest(ctx context.Context, authCtx authdom.AuthContext, method, path string) (fgdom.CheckResult, error) {
	_ = ctx

	profileID := strings.TrimSpace(authCtx.ProfileID)
	tier := strings.ToLower(strings.TrimSpace(authCtx.Tier))
	if profileID == "" || tier == "" {
		return fgdom.CheckResult{}, fgdom.ErrFeatureGateContextMissing
	}

	method = strings.ToUpper(strings.TrimSpace(method))
	path = normalizePath(path)
	path = resolveGatePath(method, path)

	gate, ok := routeGateFor(method, path)
	if !ok {
		return fgdom.CheckResult{
			Allowed:   true,
			ProfileID: profileID,
			Tier:      tier,
		}, nil
	}

	s.mu.RLock()
	cache := s.cache
	s.mu.RUnlock()

	cv, ok := cache.byKey[gate.configKey]
	if !ok {
		return fgdom.CheckResult{
			ProfileID: profileID,
			Tier:      tier,
			ConfigKey: gate.configKey,
		}, fgdom.ErrConfigNotFound
	}

	value := evaluateConfig(cv, authCtx)
	denied := shouldDeny(gate.denyMode, value)

	result := fgdom.CheckResult{
		Allowed:        !denied,
		ConfigKey:      gate.configKey,
		EvaluatedValue: value,
		ProfileID:      profileID,
		Tier:           tier,
	}

	if denied {
		log.Printf(
			"feature gate denied profile_id=%s tier=%s config_key=%s evaluated_value=%d endpoint=%s",
			profileID,
			tier,
			gate.configKey,
			value,
			path,
		)
		return result, fgdom.ErrFeatureGateDenied
	}

	return result, nil
}

func evaluateConfig(cv fgdom.ConfigVariable, authCtx authdom.AuthContext) int {
	for _, rule := range cv.Rules {
		if ruleMatches(rule, authCtx) {
			return rule.Value
		}
	}
	return cv.DefaultValue
}

func ruleMatches(rule fgdom.Rule, authCtx authdom.AuthContext) bool {
	if !criteriaMatch(rule.Filter.Inclusions, authCtx, true) {
		return false
	}
	if criteriaMatch(rule.Filter.Exclusions, authCtx, false) {
		return false
	}
	return true
}

func criteriaMatch(criteria fgdom.RuleCriteria, authCtx authdom.AuthContext, isInclusion bool) bool {
	hasProfile := len(criteria.ProfileIDs) > 0
	hasCohort := len(criteria.Cohorts) > 0
	hasTier := len(criteria.Tiers) > 0

	if !hasProfile && !hasCohort && !hasTier {
		if isInclusion {
			return false
		}
		return false
	}

	if hasProfile && !containsString(criteria.ProfileIDs, authCtx.ProfileID) {
		return false
	}
	if hasCohort && !containsAny(criteria.Cohorts, authCtx.Cohorts) {
		return false
	}
	if hasTier && !containsString(criteria.Tiers, strings.ToLower(strings.TrimSpace(authCtx.Tier))) {
		return false
	}

	return true
}

func containsString(values []string, target string) bool {
	target = strings.TrimSpace(target)
	for _, value := range values {
		if strings.TrimSpace(value) == target {
			return true
		}
	}
	return false
}

func containsAny(required, actual []string) bool {
	for _, req := range required {
		if containsString(actual, req) {
			return true
		}
	}
	return false
}

func shouldDeny(mode denyMode, value int) bool {
	switch mode {
	case denyWhenEqualsOne:
		return value == 1
	case denyWhenEqualsZero:
		return value == 0
	default:
		return false
	}
}

func routeGateFor(method, path string) (routeGate, bool) {
	gates := hardcodedRouteGates()
	gate, ok := gates[routeKey(method, path)]
	return gate, ok
}

func resolveGatePath(method, path string) string {
	gates := hardcodedRouteGates()
	if _, ok := gates[routeKey(method, path)]; ok {
		return path
	}

	for key := range gates {
		parts := strings.SplitN(key, ":", 2)
		if len(parts) != 2 || parts[0] != method {
			continue
		}
		template := parts[1]
		if matchDynamicPath(template, path) {
			return template
		}
	}
	return path
}

func matchDynamicPath(template, path string) bool {
	return matchSegments(splitPath(path), splitPath(template))
}

func splitPath(path string) []string {
	if path == "/" {
		return []string{"/"}
	}
	return strings.Split(strings.Trim(path, "/"), "/")
}

func matchSegments(request, template []string) bool {
	if len(request) != len(template) {
		return false
	}

	for i := range template {
		t := template[i]
		r := request[i]

		if strings.HasPrefix(t, "{") && strings.HasSuffix(t, "}") {
			key := strings.TrimSuffix(strings.TrimPrefix(t, "{"), "}")
			if key == "" {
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

func hardcodedRouteGates() map[string]routeGate {
	return map[string]routeGate{
		routeKey("POST", "/v1/speech-to-text"): {
			configKey: "speech_to_text_enabled",
			denyMode:  denyWhenEqualsZero,
		},
		routeKey("POST", "/v1/text-to-speech"): {
			configKey: "speech_to_text_enabled",
			denyMode:  denyWhenEqualsZero,
		},
		routeKey("POST", "/v1/speech-to-text-translate"): {
			configKey: "speech_to_text_enabled",
			denyMode:  denyWhenEqualsZero,
		},
		routeKey("POST", "/v1/agents/create"): {
			configKey: "block_inference_for_users",
			denyMode:  denyWhenEqualsOne,
		},
		routeKey("GET", "/v1/agents/{id}/analytics"): {
			configKey: "block_inference_for_users",
			denyMode:  denyWhenEqualsOne,
		},
	}
}

func sortRules(rules []fgdom.Rule) []fgdom.Rule {
	if len(rules) <= 1 {
		return rules
	}

	sorted := make([]fgdom.Rule, len(rules))
	copy(sorted, rules)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Priority > sorted[j].Priority
	})
	return sorted
}

func routeKey(method, path string) string {
	return fmt.Sprintf("%s:%s", method, path)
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
