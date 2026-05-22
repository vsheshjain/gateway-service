package domain

import "errors"

var (
	ErrRouteNotFound    = errors.New("route_not_found")
	ErrMethodNotAllowed = errors.New("method_not_allowed")
	ErrUpstreamFailure  = errors.New("upstream_failure")
)
