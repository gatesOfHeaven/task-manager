# -----------------------------
# Variables
# -----------------------------

APP_NAME     = task-manager
MIGRATIONS   = ./.sql/migrations
DB_URL      ?= postgresql://$(DB_USERNAME):$(DB_PASSWORD)@localhost:$(DB_PORT)/$(DB_NAME)?sslmode=disable

-include .env
export

# -----------------------------
# Database migrations
# -----------------------------

## Create a new migration: make migrate-create name=<migration_name>
migrate-1:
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

# -----------------------------
# Docker
# -----------------------------

## Build containers
docker-build:
	docker-compose build

## Start containers
docker-up:
	docker-compose up

## Start with rebuild
docker-up-build:
	docker-compose up --build

## Stop containers
docker-down:
	docker-compose down

## Show logs
docker-logs:
	docker-compose logs -f

# -----------------------------
# Full dev cycle
# -----------------------------

## Migrate + generate sqlc
gen:
	make migrate-up
	make sqlc
