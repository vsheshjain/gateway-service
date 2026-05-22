package tieraccess

import (
	"context"
	"time"

	authdom "gateway-service/internal/domain/auth"
	tadom "gateway-service/internal/domain/tieraccess"
)

type Usecase interface {
	LoadPolicies(ctx context.Context) error
	StartPolicyRefresh(ctx context.Context, interval time.Duration)
	CheckRequest(ctx context.Context, authCtx authdom.AuthContext, method, path string) (tadom.CheckResult, error)
}
