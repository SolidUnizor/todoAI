.PHONY: help setup up down migrate-up migrate-down run build test clean logs

# Project Variables
APP_NAME      := todoai
PORT          := 8080
DB_HOST       := localhost
DB_PORT       := 5432
DB_USER       := postgres
DB_PASS       := postgres
DB_NAME       := todoai
DB_URL        := postgres://$(DB_USER):$(DB_PASS)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable
MIGRATE_PATH  := ./migrations

help:
	@echo "🛠  Available commands:"
	@echo "  make setup        - Download & tidy Go dependencies"
	@echo "  make up           - Start PostgreSQL & dependencies via Docker Compose"
	@echo "  make down         - Stop & remove Docker containers"
	@echo "  make migrate-up   - Apply database migrations"
	@echo "  make migrate-down - Rollback last migration"
	@echo "  make run          - Run Go app locally (requires .env)"
	@echo "  make build        - Build optimized Go binary"
	@echo "  make test         - Run unit tests with race detection"
	@echo "  make clean        - Remove binary & stop Docker"
	@echo "  make logs         - Tail application logs"

setup:
	@go mod download
	@go mod tidy

up:
	@docker compose up -d

down:
	@docker compose down -v

migrate-up:
	@which migrate >/dev/null 2>&1 || go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@migrate -path $(MIGRATE_PATH) -database "$(DB_URL)" up

migrate-down:
	@migrate -path $(MIGRATE_PATH) -database "$(DB_URL)" down 1

run: setup
	@go run ./cmd/server/main.go

build:
	@CGO_ENABLED=0 go build -ldflags="-s -w" -o $(APP_NAME) ./cmd/server/main.go

test:
	@go test -v -race -count=1 -cover ./...

clean:
	@rm -f $(APP_NAME)
	@docker compose down -v
	@docker system prune -f --volumes

logs:
	@docker compose logs -f app