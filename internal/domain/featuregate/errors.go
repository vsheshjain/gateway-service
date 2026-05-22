package featuregate

import "errors"

var (
	ErrFeatureGateDenied        = errors.New("feature_gate_denied")
	ErrFeatureGateContextMissing = errors.New("feature_gate_context_missing")
	ErrConfigNotFound           = errors.New("config_not_found")
)
