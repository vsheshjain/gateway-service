package main

import (
	"context"
	"fmt"
	"gateway-service/external"
	"gateway-service/internal/config"
	"gateway-service/internal/database"
	"gateway-service/internal/repository"
	"gateway-service/internal/server"
	"gateway-service/internal/usecase"
	"log"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/joho/godotenv/autoload"
)

func gracefulShutdown(fiberServer *server.FiberServer, done chan bool) {
	// Create context that listens for the interrupt signal from the OS.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Listen for the interrupt signal.
	<-ctx.Done()

	log.Println("shutting down gracefully, press Ctrl+C again to force")
	stop() // Allow Ctrl+C to force shutdown

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := fiberServer.ShutdownWithContext(ctx); err != nil {
		log.Printf("Server forced to shutdown with error: %v", err)
	}

	log.Println("Server exiting")

	// Notify the main goroutine that the shutdown is complete
	done <- true
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config load failed: %v", err)
	}

	gormDB, err := database.InitGormWithAutoMigrate(cfg.PostgresDSN(), &repository.EndpointRouteModel{})
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}

	routeRepo, err := repository.NewGormRouteRepository(gormDB)
	if err != nil {
		log.Fatalf("repository init failed: %v", err)
	}

	var upstreamClient usecase.UpstreamClient
	if cfg.UseStubExternal {
		upstreamClient = external.NewStubUpstreamClient()
	} else {
		upstreamClient = external.NewHTTPUpstreamClient(cfg.UpstreamTimeout)
	}

	gatewayUsecase := usecase.NewGatewayService(routeRepo, upstreamClient)
	if err := gatewayUsecase.LoadRoutes(context.Background()); err != nil {
		log.Fatalf("route cache bootstrap failed: %v", err)
	}

	server := server.New(gatewayUsecase)

	server.RegisterFiberRoutes()

	// Create a done channel to signal when the shutdown is complete
	done := make(chan bool, 1)

	go func() {
		err := server.Listen(fmt.Sprintf(":%d", cfg.Port))
		if err != nil {
			panic(fmt.Sprintf("http server error: %s", err))
		}
	}()

	// Run graceful shutdown in a separate goroutine
	go gracefulShutdown(server, done)

	// Wait for the graceful shutdown to complete
	<-done
	log.Println("Graceful shutdown complete.")
}
