# Simple Makefile for a Go project

# Build the application
all: build test

build:
	@echo "Building..."
	
	
	@go build -o main cmd/api/main.go

build-mocks:
	@echo "Building mock backends..."
	@go build -o mock-backends cmd/mock-backends/main.go

build-seeder:
	@echo "Building routes seed binary..."
	@go build -o seed-routes cmd/seed-routes/main.go

build-auth-seeder:
	@echo "Building auth seed binary..."
	@go build -o seed-auth cmd/seed-auth/main.go

build-rate-limit-seeder:
	@echo "Building rate-limit seed binary..."
	@go build -o seed-rate-limits cmd/seed-rate-limits/main.go

build-tier-access-seeder:
	@echo "Building tier-access seed binary..."
	@go build -o seed-tier-access cmd/seed-tier-access/main.go

build-feature-gate-seeder:
	@echo "Building feature-gate seed binary..."
	@go build -o seed-feature-gate cmd/seed-feature-gate/main.go

# Run the application
run:
	@go run cmd/api/main.go

run-mocks:
	@go run cmd/mock-backends/main.go

seed-routes:
	@go run cmd/seed-routes/main.go

seed-auth:
	@go run cmd/seed-auth/main.go

seed-rate-limits:
	@go run cmd/seed-rate-limits/main.go

seed-tier-access:
	@go run cmd/seed-tier-access/main.go

seed-feature-gate:
	@go run cmd/seed-feature-gate/main.go

seed-all: seed-routes seed-auth seed-rate-limits seed-tier-access seed-feature-gate
	@echo "All seeds completed."

# Start only Postgres (required before make run / make seed-routes)
docker-db:
	@if docker compose up psql_bp -d 2>/dev/null; then \
		: ; \
	else \
		echo "Falling back to Docker Compose V1"; \
		docker-compose up psql_bp -d; \
	fi

# Start only Redis (required for rate limiting)
docker-redis:
	@if docker compose up redis_bp -d 2>/dev/null; then \
		: ; \
	else \
		echo "Falling back to Docker Compose V1"; \
		docker-compose up redis_bp -d; \
	fi

# Create all compose services (Postgres + mock backends in Docker)
docker-run:
	@if docker compose up --build 2>/dev/null; then \
		: ; \
	else \
		echo "Falling back to Docker Compose V1"; \
		docker-compose up --build; \
	fi

# Shutdown DB container
docker-down:
	@if docker compose down 2>/dev/null; then \
		: ; \
	else \
		echo "Falling back to Docker Compose V1"; \
		docker-compose down; \
	fi

# Test the application
test:
	@echo "Testing..."
	@go test ./... -v
# Integrations Tests for the application
itest:
	@echo "Running integration tests..."
	@go test ./internal/database -v

# Clean the binary
clean:
	@echo "Cleaning..."
	@rm -f main
	@rm -f mock-backends
	@rm -f seed-routes
	@rm -f seed-auth
	@rm -f seed-rate-limits
	@rm -f seed-tier-access
	@rm -f seed-feature-gate

# Live Reload
watch:
	@if command -v air > /dev/null; then \
            air; \
            echo "Watching...";\
        else \
            read -p "Go's 'air' is not installed on your machine. Do you want to install it? [Y/n] " choice; \
            if [ "$$choice" != "n" ] && [ "$$choice" != "N" ]; then \
                go install github.com/air-verse/air@latest; \
                air; \
                echo "Watching...";\
            else \
                echo "You chose not to install air. Exiting..."; \
                exit 1; \
            fi; \
        fi

.PHONY: all build build-mocks build-seeder build-auth-seeder build-rate-limit-seeder build-tier-access-seeder build-feature-gate-seeder run run-mocks seed-routes seed-auth seed-rate-limits seed-tier-access seed-feature-gate seed-all test clean watch docker-db docker-redis docker-run docker-down itest
