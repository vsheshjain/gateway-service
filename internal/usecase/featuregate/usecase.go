package featuregate

import (
	"context"
	"time"

	authdom "gateway-service/internal/domain/auth"
	fgdom "gateway-service/internal/domain/featuregate"
)

type Usecase interface {
	LoadConfigs(ctx context.Context) error
	StartConfigRefresh(ctx context.Context, interval time.Duration)
	CheckRequest(ctx context.Context, authCtx authdom.AuthContext, method, path string) (fgdom.CheckResult, error)
}
