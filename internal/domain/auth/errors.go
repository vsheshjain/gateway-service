package auth

import "errors"

var (
	ErrMissingAuthorization = errors.New("missing_authorization")
	ErrInvalidAuthorization = errors.New("invalid_authorization")
	ErrInvalidAPIKey        = errors.New("invalid_api_key")
	ErrRevokedAPIKey        = errors.New("revoked_api_key")
	ErrExpiredAPIKey        = errors.New("expired_api_key")
	ErrAuthContextFetch     = errors.New("auth_context_fetch_failed")
)
