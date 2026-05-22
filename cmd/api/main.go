package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"gateway-service/external"
	"gateway-service/internal/config"
	"gateway-service/internal/database"
	"gateway-service/internal/repository"
	authrepo "gateway-service/internal/repository/auth"
	"gateway-service/internal/repository/routes"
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

	gormDB, err := database.InitGormWithAutoMigrate(cfg.PostgresDSN(), &routes.Model{}, &authrepo.Model{})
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

	uc := usecase.New(repo, upstreamClient, authContextClient)
	if err := uc.Gateway.LoadRoutes(context.Background()); err != nil {
		log.Fatalf("route cache bootstrap failed: %v", err)
	}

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
