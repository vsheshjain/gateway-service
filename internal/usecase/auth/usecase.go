package auth

import (
	"context"

	authdom "gateway-service/internal/domain/auth"
)

type AuthContextClient interface {
	FetchAuthContext(ctx context.Context, profileID string) (authdom.AuthContext, error)
}

type Usecase interface {
	AuthenticateRequest(ctx context.Context, authorization string) (authdom.AuthContext, error)
	CreateAPIKey(ctx context.Context, req authdom.CreateAPIKeyRequest) (authdom.CreateAPIKeyResponse, error)
	ListAPIKeys(ctx context.Context, limit int) ([]authdom.APIKey, error)
	RevokeAPIKey(ctx context.Context, id string) error
}
