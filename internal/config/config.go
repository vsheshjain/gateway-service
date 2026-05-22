package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type AppConfig struct {
	Port                           int
	UseStubExternal                bool
	UpstreamTimeout                time.Duration
	AuthContextTimeout             time.Duration
	RateLimitCacheRefreshInterval  time.Duration
	TierPolicyCacheRefreshInterval  time.Duration
	FeatureGateCacheRefreshInterval time.Duration
	ServiceBaseURLs                 map[string]string
	ProfileServiceURL              string
	RedisHost                      string
	RedisPort                      int
	RedisPassword                  string
	RedisDB                        int
	DBHost                         string
	DBPort                         int
	DBName                         string
	DBUser                         string
	DBPassword                     string
	DBSchema                       string
}

func Load() (AppConfig, error) {
	port := intWithDefault("PORT", 8080)
	timeoutMs := intWithDefault("UPSTREAM_TIMEOUT_MS", 5000)
	authTimeoutMs := intWithDefault("AUTH_CONTEXT_TIMEOUT_MS", 50)
	rateLimitRefreshSec := intWithDefault("RATE_LIMIT_CACHE_REFRESH_SEC", 60)
	tierPolicyRefreshSec := intWithDefault("TIER_POLICY_CACHE_REFRESH_SEC", 60)
	featureGateRefreshSec := intWithDefault("FEATURE_GATE_CACHE_REFRESH_SEC", 60)
	useStub := boolWithDefault("USE_STUB_EXTERNAL", false)

	cfg := AppConfig{
		Port:                           port,
		UseStubExternal:                useStub,
		UpstreamTimeout:                time.Duration(timeoutMs) * time.Millisecond,
		AuthContextTimeout:             time.Duration(authTimeoutMs) * time.Millisecond,
		RateLimitCacheRefreshInterval:  time.Duration(rateLimitRefreshSec) * time.Second,
		TierPolicyCacheRefreshInterval:  time.Duration(tierPolicyRefreshSec) * time.Second,
		FeatureGateCacheRefreshInterval: time.Duration(featureGateRefreshSec) * time.Second,
		ServiceBaseURLs: map[string]string{
			"translate-service":     stringWithDefault("TRANSLATE_SERVICE_URL", "http://localhost:8090"),
			"transliterate-service": stringWithDefault("TRANSLITERATE_SERVICE_URL", "http://localhost:8090"),
			"speech-service":        stringWithDefault("SPEECH_SERVICE_URL", "http://localhost:8090"),
			"agents-service":        stringWithDefault("AGENTS_SERVICE_URL", "http://localhost:8090"),
		},
		ProfileServiceURL: stringWithDefault("PROFILE_SERVICE_URL", "http://localhost:8090"),
		RedisHost:         stringWithDefault("REDIS_HOST", "localhost"),
		RedisPort:         intWithDefault("REDIS_PORT", 6379),
		RedisPassword:     stringWithDefault("REDIS_PASSWORD", ""),
		RedisDB:           intWithDefault("REDIS_DB", 0),
		DBHost:            stringWithDefault("BLUEPRINT_DB_HOST", "localhost"),
		DBPort:            intWithDefault("BLUEPRINT_DB_PORT", 5432),
		DBName:            stringWithDefault("BLUEPRINT_DB_DATABASE", "blueprint"),
		DBUser:            stringWithDefault("BLUEPRINT_DB_USERNAME", "melkey"),
		DBPassword:        stringWithDefault("BLUEPRINT_DB_PASSWORD", "password1234"),
		DBSchema:          stringWithDefault("BLUEPRINT_DB_SCHEMA", "public"),
	}

	if cfg.Port <= 0 {
		return AppConfig{}, fmt.Errorf("invalid PORT: %d", cfg.Port)
	}
	if cfg.UpstreamTimeout <= 0 {
		return AppConfig{}, fmt.Errorf("invalid UPSTREAM_TIMEOUT_MS: %d", timeoutMs)
	}
	if cfg.AuthContextTimeout <= 0 {
		return AppConfig{}, fmt.Errorf("invalid AUTH_CONTEXT_TIMEOUT_MS: %d", authTimeoutMs)
	}
	if cfg.RateLimitCacheRefreshInterval <= 0 {
		return AppConfig{}, fmt.Errorf("invalid RATE_LIMIT_CACHE_REFRESH_SEC: %d", rateLimitRefreshSec)
	}
	if cfg.TierPolicyCacheRefreshInterval <= 0 {
		return AppConfig{}, fmt.Errorf("invalid TIER_POLICY_CACHE_REFRESH_SEC: %d", tierPolicyRefreshSec)
	}
	if cfg.FeatureGateCacheRefreshInterval <= 0 {
		return AppConfig{}, fmt.Errorf("invalid FEATURE_GATE_CACHE_REFRESH_SEC: %d", featureGateRefreshSec)
	}
	if cfg.RedisPort <= 0 {
		return AppConfig{}, fmt.Errorf("invalid REDIS_PORT: %d", cfg.RedisPort)
	}
	if cfg.RedisDB < 0 {
		return AppConfig{}, fmt.Errorf("invalid REDIS_DB: %d", cfg.RedisDB)
	}

	return cfg, nil
}

func (c AppConfig) RedisAddr() string {
	return fmt.Sprintf("%s:%d", c.RedisHost, c.RedisPort)
}

func (c AppConfig) PostgresDSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable search_path=%s",
		c.DBHost,
		c.DBPort,
		c.DBUser,
		c.DBPassword,
		c.DBName,
		c.DBSchema,
	)
}

func stringWithDefault(key, def string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return def
}

func intWithDefault(key string, def int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return def
	}

	n, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}

	return n
}

func boolWithDefault(key string, def bool) bool {
	raw := os.Getenv(key)
	if raw == "" {
		return def
	}

	ok, err := strconv.ParseBool(raw)
	if err != nil {
		return def
	}

	return ok
}
