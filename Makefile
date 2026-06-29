.PHONY: help build run seed sync sync-dry sqlc migrate-up migrate-down migrate-create migrate-version migrate-force test vet fmt lint lint-fix tidy docker-build up down start stop logs debug-up debug-down debug-start debug-stop clean

DEBUG_COMPOSE := docker compose -f docker-compose.yml -f docker-compose.debug.yml

APP := notifications-api
GOLANGCI_VERSION ?= v2.12.2
MIGRATE_VERSION ?= v4.19.1
SQLC_VERSION ?= v1.31.1
GOBIN ?= $(shell go env GOPATH)/bin
MIGRATIONS_DIR := internal/db/migrations
DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/notifications?sslmode=disable

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

build: ## Build the server binary into ./bin
	go build -o bin/server ./cmd/server

run: ## Run the server locally (needs Postgres reachable via DATABASE_URL)
	go run ./cmd/server

seed: ## Seed the DB with 1M users and 10M notifications (TRUNCATEs first)
	go run ./cmd/seed

sync: ## Rotate every user's notification statuses (unread->read->archived->unread), 50 users/batch
	go run ./cmd/sync

sync-dry: ## Preview the status rotation without writing (read-only)
	go run ./cmd/sync --dry-run

sqlc: $(GOBIN)/sqlc ## Generate type-safe DB code from internal/db/queries
	$(GOBIN)/sqlc generate

$(GOBIN)/sqlc:
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)

migrate-up: $(GOBIN)/migrate ## Apply all pending up migrations
	$(GOBIN)/migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" up

migrate-down: $(GOBIN)/migrate ## Roll back the most recent migration
	$(GOBIN)/migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" down 1

migrate-create: $(GOBIN)/migrate ## Scaffold a new migration (make migrate-create name=add_foo)
	$(GOBIN)/migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)

migrate-version: $(GOBIN)/migrate ## Print the current migration version
	$(GOBIN)/migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" version

migrate-force: $(GOBIN)/migrate ## Force the migration version (make migrate-force version=1)
	$(GOBIN)/migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" force $(version)

$(GOBIN)/migrate:
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@$(MIGRATE_VERSION)

test: ## Run all tests
	go test ./... -count=1

vet: ## Run go vet
	go vet ./...

fmt: ## Format code (gofmt -s)
	gofmt -s -w .

lint: $(GOBIN)/golangci-lint ## Run golangci-lint
	$(GOBIN)/golangci-lint run ./...

lint-fix: $(GOBIN)/golangci-lint ## Run golangci-lint with autofix
	$(GOBIN)/golangci-lint run --fix ./...

$(GOBIN)/golangci-lint:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)

tidy: ## Sync go.mod/go.sum
	go mod tidy

docker-build: ## Build the Docker image
	docker build -t $(APP):latest .

up: ## Start API + Postgres via docker compose
	docker compose up --build -d

down: ## Stop and remove containers
	docker compose down

start: ## Start the already-built containers (no rebuild)
	docker compose up --no-build -d

stop: ## Stop the running containers without removing them
	docker compose stop

logs: ## Tail the API container logs
	docker compose logs -f api

debug-up: ## Start API under Delve (remote debug on :2345) + Postgres
	$(DEBUG_COMPOSE) up --build -d

debug-down: ## Stop and remove the debug stack
	$(DEBUG_COMPOSE) down

debug-start: ## Start the already-built debug containers (no rebuild)
	$(DEBUG_COMPOSE) up --no-build -d

debug-stop: ## Stop the debug containers without removing them
	$(DEBUG_COMPOSE) stop

clean: ## Remove build artifacts
	rm -rf bin
