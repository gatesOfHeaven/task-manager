# -----------------------------
# Variables
# -----------------------------

APP_NAME     = task-manager
MIGRATIONS   = ./.sql/migrations
DB_URL      ?= postgresql://$(DB_USERNAME):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable

-include .env
export

# -----------------------------
# Database migrations
# -----------------------------

## Create a new migration: make migrate-create name=<migration_name>
migrate-create:
	migrate create -ext sql -dir $(MIGRATIONS) -seq $(name)

## Apply all pending migrations
migrate-up:
	migrate -path $(MIGRATIONS) -database "$(DB_URL)" up

## Roll back the last migration
migrate-down:
	migrate -path $(MIGRATIONS) -database "$(DB_URL)" down 1

## Roll back all migrations
migrate-drop:
	migrate -path $(MIGRATIONS) -database "$(DB_URL)" drop -f

## Show current migration version
migrate-version:
	migrate -path $(MIGRATIONS) -database "$(DB_URL)" version

## Force migration version (clears dirty state): make migrate-force version=6
migrate-force:
	migrate -path $(MIGRATIONS) -database "$(DB_URL)" force $(version)

# -----------------------------
# Code generation
# -----------------------------

## Generate sqlc database access code
sqlc:
	rm -rf internal/db
	sqlc generate

# -----------------------------
# Local development
# -----------------------------

## Run the application locally
run:
	go run main.go

## Build binary locally
build:
	go build -o bin/main .

test:
	go test -v ./...

# -----------------------------
# Docker
# -----------------------------

## Create the shared Docker network (run once)
network:
	docker network create mynet || true

## Start infrastructure (postgres, minio, dbgate)
infra-up:
	docker compose -f db-compose.yml up -d

## Stop infrastructure
infra-down:
	docker compose -f db-compose.yml down

## Start auth service (keycloak)
auth-up:
	docker compose -f auth-compose.yml up -d

## Stop auth service
auth-down:
	docker compose -f auth-compose.yml down

## Build the app image
docker-build:
	docker compose -f app-compose.yml build

## Start the full app (sqlc generate + migrate + app)
docker-up:
	docker compose -f app-compose.yml up

## Start the full app with rebuild
docker-up-build:
	docker compose -f app-compose.yml up --build

## Stop the app
docker-down:
	docker compose -f app-compose.yml down

## Show app logs
docker-logs:
	docker compose -f app-compose.yml logs -f

## Start the entire application (network + infra + auth + app)
up:
	docker network create mynet || true
	docker compose -f db-compose.yml up -d
	docker compose -f auth-compose.yml up -d
	docker compose -f app-compose.yml up

## Stop the entire application
down: infra-down auth-down docker-down

# -----------------------------
# Full dev cycle
# -----------------------------

## Migrate + generate sqlc
gen:
	make migrate-up
	make sqlc