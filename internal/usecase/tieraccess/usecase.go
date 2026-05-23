package tieraccess

import (
	"context"

	authdom "gateway-service/internal/domain/auth"
	tadom "gateway-service/internal/domain/tieraccess"
)

type Usecase interface {
	CheckRequest(ctx context.Context, authCtx authdom.AuthContext, method, path string) (tadom.CheckResult, error)
}
