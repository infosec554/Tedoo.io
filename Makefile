
APP_NAME=clean_arch
APP_PORT=8080

DB_HOST=clean_arch_db
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=secret
DB_NAME=clean_arch
DB_DSN=postgres://$(DB_USER):$(DB_PASSWORD)@localhost:5438/$(DB_NAME)?sslmode=disable
# Note: For running migrations from host, use localhost:5438. For inside docker, use clean_arch_db:5432.
# Since make commands run on host, I'll default DSN to localhost port if possible, or just note it.
# Actually, standard Make command usually assumes running from host, so localhost:5438 is correct if running `make migrate-up` from host while docker is running.

# --- Tools ---
MIGRATE=$(shell which migrate 2>/dev/null)



up: ## Start containers (local development with build)
	@echo "🚀 Starting Docker Compose (local build)..."
	docker compose -f docker-compose.yaml up -d --build

up-prod: ## Start containers (production mode - uses registry image)
	@echo "🚀 Starting Docker Compose (production)..."
	docker compose up -d

down: ## Stop containers
	@echo "🛑 Stopping Docker Compose..."
	docker compose down

destroy: ## Remove everything (containers + volumes)
	@echo "🔥 Removing all Docker data..."
	docker compose down -v --remove-orphans

logs: ## Show logs for app
	@docker logs -f clean_arch_api

ps: ## Show running containers
	@docker ps --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"


migrate-up: ## Run all migrations
	@if [ -z "$(MIGRATE)" ]; then echo "❌ migrate not installed. Install it with: go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest"; exit 1; fi
	migrate -path=migrations -database "$(DB_DSN)" up

migrate-down: ## Rollback last migration
	migrate -path=migrations -database "$(DB_DSN)" down 1

migrate-drop: ## Drop all tables
	migrate -path=migrations -database "$(DB_DSN)" drop

migrate-create: ## Create new migration file
	@read -p "Migration nomi: " name; \
	migrate create -ext sql -dir migrations $$name

swag-init: ## Generate swagger docs
	swag init -g app/main.go --parseDependency --parseInternal

build: ## Build the app binary
	@echo "🏗️ Building Go app..."
	go build -o bin/$(APP_NAME) ./app/main.go

run: ## Run the app locally
	@echo "▶️ Running app locally..."
	go run ./app/main.go

lint: ## Run linter
	golangci-lint run ./...

clean: ## Remove build artifacts
	rm -rf bin
	@echo "🧹 Clean done!"
