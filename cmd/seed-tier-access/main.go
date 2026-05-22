package main

import (
	"context"
	"log"

	"gateway-service/internal/config"
	"gateway-service/internal/database"
	"gateway-service/internal/repository"
	authrepo "gateway-service/internal/repository/auth"
	ratelimitrepo "gateway-service/internal/repository/ratelimit"
	"gateway-service/internal/repository/routes"
	tieraccessrepo "gateway-service/internal/repository/tieraccess"

	_ "github.com/joho/godotenv/autoload"
)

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
	)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}

	repo, err := repository.New(gormDB)
	if err != nil {
		log.Fatalf("repository init failed: %v", err)
	}

	items := tieraccessrepo.DefaultSeed()
	if err := repo.TierAccess.Seed(context.Background(), items); err != nil {
		log.Fatalf("seed tier access failed: %v", err)
	}

	log.Printf("tier access seed completed successfully: %d permissions", len(items))
}
