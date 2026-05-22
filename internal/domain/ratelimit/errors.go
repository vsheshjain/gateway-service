package ratelimit

import "errors"

var (
	ErrRateLimitExceeded       = errors.New("rate_limit_exceeded")
	ErrTierConfigNotFound      = errors.New("tier_config_not_found")
	ErrRateLimitContextMissing = errors.New("rate_limit_context_missing")
)
