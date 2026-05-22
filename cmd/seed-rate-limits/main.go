package main

import (
	"context"
	"log"

	"gateway-service/internal/config"
	"gateway-service/internal/database"
	"gateway-service/internal/repository"
	authrepo "gateway-service/internal/repository/auth"
	ratelimitrepo "gateway-service/internal/repository/ratelimit"
	routesrepo "gateway-service/internal/repository/routes"

	_ "github.com/joho/godotenv/autoload"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config load failed: %v", err)
	}

	gormDB, err := database.InitGormWithAutoMigrate(
		cfg.PostgresDSN(),
		&routesrepo.Model{},
		&authrepo.Model{},
		&ratelimitrepo.Model{},
	)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}

	repo, err := repository.New(gormDB)
	if err != nil {
		log.Fatalf("repository init failed: %v", err)
	}

	items := ratelimitrepo.DefaultSeed()
	if err := repo.RateLimit.Seed(context.Background(), items); err != nil {
		log.Fatalf("seed rate limits failed: %v", err)
	}

	log.Printf("rate limit seed completed successfully: %d tiers", len(items))
}
