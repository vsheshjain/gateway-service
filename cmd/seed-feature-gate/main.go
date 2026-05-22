package main

import (
	"context"
	"log"

	"gateway-service/internal/config"
	"gateway-service/internal/database"
	"gateway-service/internal/repository"
	authrepo "gateway-service/internal/repository/auth"
	featuregaterepo "gateway-service/internal/repository/featuregate"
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

	items := featuregaterepo.DefaultSeed()
	if err := repo.FeatureGate.Seed(context.Background(), items); err != nil {
		log.Fatalf("seed feature gate failed: %v", err)
	}

	log.Printf("feature gate seed completed successfully: %d config variables", len(items))
}
