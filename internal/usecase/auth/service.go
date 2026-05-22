package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	authdom "gateway-service/internal/domain/auth"
	"gateway-service/internal/repository"
	authrepo "gateway-service/internal/repository/auth"
	"gorm.io/gorm"
)

type Service struct {
	repo          *repository.Repository
	contextClient AuthContextClient
}

func New(repo *repository.Repository, contextClient AuthContextClient) *Service {
	return &Service{
		repo:          repo,
		contextClient: contextClient,
	}
}

func (s *Service) AuthenticateRequest(ctx context.Context, authorization string) (authdom.AuthContext, error) {
	rawKey, err := parseBearerToken(authorization)
	if err != nil {
		return authdom.AuthContext{}, err
	}

	keyHash := hashAPIKey(rawKey)
	row, err := s.repo.Auth.FindByHash(ctx, keyHash)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return authdom.AuthContext{}, authdom.ErrInvalidAPIKey
		}
		return authdom.AuthContext{}, fmt.Errorf("lookup api key: %w", err)
	}

	if strings.ToLower(strings.TrimSpace(row.Status)) != "active" {
		return authdom.AuthContext{}, authdom.ErrRevokedAPIKey
	}
	if row.ExpiresAt != nil && row.ExpiresAt.Before(time.Now().UTC()) {
		return authdom.AuthContext{}, authdom.ErrExpiredAPIKey
	}

	authCtx, err := s.contextClient.FetchAuthContext(ctx, row.ProfileID)
	if err != nil {
		return authdom.AuthContext{}, fmt.Errorf("%w: %v", authdom.ErrAuthContextFetch, err)
	}

	if authCtx.ProfileID == "" {
		authCtx.ProfileID = row.ProfileID
	}
	return authCtx, nil
}

func (s *Service) CreateAPIKey(ctx context.Context, req authdom.CreateAPIKeyRequest) (authdom.CreateAPIKeyResponse, error) {
	profileID := strings.TrimSpace(req.ProfileID)
	if err := authdom.ValidateProfileID(profileID); err != nil {
		return authdom.CreateAPIKeyResponse{}, fmt.Errorf("profile_id must be exactly 10 alphanumeric characters")
	}

	rawKey, err := generateRawAPIKey()
	if err != nil {
		return authdom.CreateAPIKeyResponse{}, fmt.Errorf("generate api key: %w", err)
	}

	created, err := s.repo.Auth.Create(ctx, authrepo.Model{
		ProfileID: profileID,
		KeyHash:   hashAPIKey(rawKey),
		KeyPrefix: keyPrefix(rawKey),
		Status:    "active",
		ExpiresAt: req.ExpiresAt,
	})
	if err != nil {
		return authdom.CreateAPIKeyResponse{}, fmt.Errorf("create api key: %w", err)
	}

	return authdom.CreateAPIKeyResponse{
		ID:        created.ID,
		APIKey:    rawKey,
		KeyPrefix: created.KeyPrefix,
	}, nil
}

func (s *Service) ListAPIKeys(ctx context.Context, limit int) ([]authdom.APIKey, error) {
	rows, err := s.repo.Auth.List(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("list api keys: %w", err)
	}

	out := make([]authdom.APIKey, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.ToDomain())
	}
	return out, nil
}

func (s *Service) RevokeAPIKey(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("id is required")
	}
	if err := s.repo.Auth.Revoke(ctx, id); err != nil {
		return fmt.Errorf("revoke api key: %w", err)
	}
	return nil
}

func parseBearerToken(header string) (string, error) {
	if strings.TrimSpace(header) == "" {
		return "", authdom.ErrMissingAuthorization
	}
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", authdom.ErrInvalidAuthorization
	}

	raw := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	if raw == "" {
		return "", authdom.ErrInvalidAuthorization
	}
	return raw, nil
}

func hashAPIKey(rawKey string) string {
	sum := sha256.Sum256([]byte(rawKey))
	return hex.EncodeToString(sum[:])
}

func generateRawAPIKey() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "sk_live_" + hex.EncodeToString(buf), nil
}

func keyPrefix(rawKey string) string {
	out := rawKey
	if len(out) > 16 {
		out = out[:16]
	}
	return out
}
