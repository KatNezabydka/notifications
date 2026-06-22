.PHONY: help build run test vet fmt lint lint-fix tidy docker-build up down logs clean

APP := notifications-api
GOLANGCI_VERSION ?= v1.62.2
GOBIN ?= $(shell go env GOPATH)/bin

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

build: ## Build the server binary into ./bin
	go build -o bin/server ./cmd/server

run: ## Run the server locally (needs Postgres reachable via DATABASE_URL)
	go run ./cmd/server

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
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@$(GOLANGCI_VERSION)

tidy: ## Sync go.mod/go.sum
	go mod tidy

docker-build: ## Build the Docker image
	docker build -t $(APP):latest .

up: ## Start API + Postgres via docker compose
	docker compose up --build -d

down: ## Stop and remove containers
	docker compose down

logs: ## Tail the API container logs
	docker compose logs -f api

clean: ## Remove build artifacts
	rm -rf bin
