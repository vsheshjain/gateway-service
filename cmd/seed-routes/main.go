package main

import (
	"context"
	"log"

	"gateway-service/internal/config"
	"gateway-service/internal/database"
	"gateway-service/internal/repository"
	"gateway-service/internal/repository/routes"

	_ "github.com/joho/godotenv/autoload"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config load failed: %v", err)
	}

	gormDB, err := database.InitGormWithAutoMigrate(cfg.PostgresDSN(), &routes.Model{})
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}

	repo, err := repository.New(gormDB)
	if err != nil {
		log.Fatalf("repository init failed: %v", err)
	}

	ctx := context.Background()
	seedRoutes := routes.DefaultSeed(cfg.ServiceBaseURLs)
	if err := repo.Routes.Seed(ctx, seedRoutes); err != nil {
		log.Fatalf("seed routes failed: %v", err)
	}

	log.Printf("seed completed successfully: %d routes", len(seedRoutes))
}
