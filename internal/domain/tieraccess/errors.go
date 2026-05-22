package tieraccess

import "errors"

var (
	ErrTierAccessDenied         = errors.New("tier_access_denied")
	ErrTierPolicyNotFound       = errors.New("tier_policy_not_found")
	ErrTierAccessContextMissing = errors.New("tier_access_context_missing")
)
