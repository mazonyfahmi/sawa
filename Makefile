.PHONY: dev test lint build migrate seed clean help

# Default target
.DEFAULT_GOAL := help

# Variables
BINARY_NAME := sawaa-api
GO := go
DOCKER_COMPOSE := docker compose

## help: Show this help message
help:
	@echo "SAWAA Backend - Available Commands:"
	@echo ""
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'

## dev: Start development environment (docker-compose up + run API)
dev:
	$(DOCKER_COMPOSE) up -d postgres minio minio-setup mailhog
	@echo "Waiting for services to be ready..."
	@sleep 5
	$(GO) run ./cmd/api

## dev-docker: Start all services including API in Docker
dev-docker:
	$(DOCKER_COMPOSE) up --build

## down: Stop all docker services
down:
	$(DOCKER_COMPOSE) down

## test: Run all tests
test:
	$(GO) test -v -race -coverprofile=coverage.out ./...

## test-unit: Run unit tests only
test-unit:
	$(GO) test -v -short ./...

## test-integration: Run integration tests (requires docker)
test-integration:
	$(DOCKER_COMPOSE) -f docker-compose.test.yml up -d postgres
	@sleep 3
	$(GO) test -v -tags=integration ./internal/adapters/postgres/...
	$(DOCKER_COMPOSE) -f docker-compose.test.yml down

## lint: Run linter
lint:
	golangci-lint run ./...

## fmt: Format code
fmt:
	$(GO) fmt ./...
	goimports -w .

## build: Build the binary
build:
	$(GO) build -ldflags="-w -s" -o bin/$(BINARY_NAME) ./cmd/api

## migrate: Run database migrations
migrate:
	$(GO) run ./cmd/migrate up

## migrate-down: Rollback last migration
migrate-down:
	$(GO) run ./cmd/migrate down

## migrate-create: Create a new migration (usage: make migrate-create name=create_users)
migrate-create:
	$(GO) run ./cmd/migrate create $(name)

## seed: Seed database with test data
seed:
	$(GO) run ./cmd/seed

## clean: Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out

## docker-build: Build Docker image
docker-build:
	docker build -t sawaa-api:latest .

## generate: Generate code (OpenAPI, mocks)
generate:
	$(GO) generate ./...

## deps: Download dependencies
deps:
	$(GO) mod download
	$(GO) mod tidy

## security: Run security scan
security:
	gosec ./...

## coverage: Show test coverage
coverage: test
	$(GO) tool cover -html=coverage.out
