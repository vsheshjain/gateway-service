package main

import (
	"context"
	"log"

	"gateway-service/internal/config"
	"gateway-service/internal/database"
	"gateway-service/internal/repository"
	authrepo "gateway-service/internal/repository/auth"
	authroutes "gateway-service/internal/repository/routes"

	_ "github.com/joho/godotenv/autoload"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config load failed: %v", err)
	}

	gormDB, err := database.InitGormWithAutoMigrate(cfg.PostgresDSN(), &authroutes.Model{}, &authrepo.Model{})
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}

	repo, err := repository.New(gormDB)
	if err != nil {
		log.Fatalf("repository init failed: %v", err)
	}

	items := authrepo.ToSeedModels(authrepo.DefaultSeed())
	if err := repo.Auth.Seed(context.Background(), items); err != nil {
		log.Fatalf("seed auth failed: %v", err)
	}

	log.Printf("auth seed completed successfully: %d keys", len(items))
}
