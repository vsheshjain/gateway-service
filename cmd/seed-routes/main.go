package main

import (
	"context"
	"log"

	"gateway-service/internal/config"
	"gateway-service/internal/database"
	"gateway-service/internal/repository"

	_ "github.com/joho/godotenv/autoload"
)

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

	ctx := context.Background()
	defaultRoutes := repository.BuildDefaultEndpointRoutes(cfg.ServiceBaseURLs)
	if err := routeRepo.SeedEndpointRoutes(ctx, defaultRoutes); err != nil {
		log.Fatalf("seed routes failed: %v", err)
	}

	log.Printf("seed completed successfully: %d routes", len(defaultRoutes))
}
