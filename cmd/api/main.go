package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"gateway-service/external"
	ext_ratelimit "gateway-service/external/ratelimit"
	"gateway-service/internal/config"
	"gateway-service/internal/database"
	"gateway-service/internal/repository"
	authrepo "gateway-service/internal/repository/auth"
	ratelimitrepo "gateway-service/internal/repository/ratelimit"
	"gateway-service/internal/repository/routes"
	featuregaterepo "gateway-service/internal/repository/featuregate"
	tieraccessrepo "gateway-service/internal/repository/tieraccess"
	"gateway-service/internal/server"
	"gateway-service/internal/usecase"

	_ "github.com/joho/godotenv/autoload"
)

func gracefulShutdown(fiberServer *server.FiberServer, done chan bool) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()

	log.Println("shutting down gracefully, press Ctrl+C again to force")
	stop()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := fiberServer.ShutdownWithContext(ctx); err != nil {
		log.Printf("Server forced to shutdown with error: %v", err)
	}

	log.Println("Server exiting")
	done <- true
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config load failed: %v", err)
	}

	gormDB, err := database.InitGormWithAutoMigrate(
		cfg.PostgresDSN(),
		&routes.Model{},
		&authrepo.Model{},
		&ratelimitrepo.Model{},
		&tieraccessrepo.TierModel{},
		&tieraccessrepo.PermissionModel{},
		&featuregaterepo.VariableModel{},
		&featuregaterepo.RuleModel{},
	)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}

	repo, err := repository.New(gormDB)
	if err != nil {
		log.Fatalf("repository init failed: %v", err)
	}

	var upstreamClient usecase.UpstreamClient
	if cfg.UseStubExternal {
		upstreamClient = external.NewStubUpstreamClient()
	} else {
		upstreamClient = external.NewHTTPUpstreamClient(cfg.UpstreamTimeout)
	}

	var authContextClient usecase.AuthContextClient
	if cfg.UseStubExternal {
		authContextClient = external.NewStubAuthContextClient()
	} else {
		authContextClient = external.NewHTTPAuthContextClient(cfg.ProfileServiceURL, cfg.AuthContextTimeout)
	}

	rateLimitStore := ext_ratelimit.NewRedisStore(cfg.RedisAddr(), cfg.RedisPassword, cfg.RedisDB)
	redisStartupCtx, cancelRedisStartup := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelRedisStartup()
	if err := rateLimitStore.Ping(redisStartupCtx); err != nil {
		log.Fatalf("redis startup check failed: %v", err)
	}

	uc := usecase.New(repo, upstreamClient, authContextClient, rateLimitStore)
	if err := uc.Gateway.LoadRoutes(context.Background()); err != nil {
		log.Fatalf("route cache bootstrap failed: %v", err)
	}
	if err := uc.RateLimit.LoadTierConfigs(context.Background()); err != nil {
		log.Fatalf("rate limit cache bootstrap failed: %v", err)
	}
	uc.RateLimit.StartTierConfigRefresh(context.Background(), cfg.RateLimitCacheRefreshInterval)
	if err := uc.TierAccess.LoadPolicies(context.Background()); err != nil {
		log.Fatalf("tier access policy bootstrap failed: %v", err)
	}
	uc.TierAccess.StartPolicyRefresh(context.Background(), cfg.TierPolicyCacheRefreshInterval)
	if err := uc.FeatureGate.LoadConfigs(context.Background()); err != nil {
		log.Fatalf("feature gate config bootstrap failed: %v", err)
	}
	uc.FeatureGate.StartConfigRefresh(context.Background(), cfg.FeatureGateCacheRefreshInterval)

	fiberServer := server.New(uc)
	fiberServer.RegisterFiberRoutes()

	done := make(chan bool, 1)

	go func() {
		if err := fiberServer.Listen(fmt.Sprintf(":%d", cfg.Port)); err != nil {
			panic(fmt.Sprintf("http server error: %s", err))
		}
	}()

	go gracefulShutdown(fiberServer, done)
	<-done
	log.Println("Graceful shutdown complete.")
}
