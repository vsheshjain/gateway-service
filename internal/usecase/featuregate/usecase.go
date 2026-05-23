package featuregate

import (
	"context"

	authdom "gateway-service/internal/domain/auth"
	fgdom "gateway-service/internal/domain/featuregate"
)

type Usecase interface {
	CheckRequest(ctx context.Context, authCtx authdom.AuthContext, method, path string) (fgdom.CheckResult, error)
}
