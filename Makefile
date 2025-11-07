.PHONY: help setup build run test clean docker-up docker-down migrate-up migrate-down migrate-create swagger air lint

# Variables
APP_NAME=todo-app-backend
REST_BINARY=bin/rest
GRAPHQL_BINARY=bin/graphql
GRPC_BINARY=bin/grpc
MIGRATION_DIR=db/migrations

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

setup: ## Setup development environment (install tools)
	@echo "Installing development tools..."
	go install github.com/cosmtrek/air@latest
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/99designs/gqlgen@latest
	@echo "Creating .env file from .env.example..."
	@if [ ! -f .env ]; then cp .env.example .env; fi
	@echo "Setup complete!"

install: ## Install dependencies
	go mod download
	go mod tidy

build-rest: ## Build REST API server
	@echo "Building REST API server..."
	@mkdir -p bin
	go build -o $(REST_BINARY) cmd/rest/main.go

build-graphql: ## Build GraphQL API server
	@echo "Building GraphQL API server..."
	@mkdir -p bin
	go build -o $(GRAPHQL_BINARY) cmd/graphql/main.go

build-grpc: ## Build gRPC API server
	@echo "Building gRPC API server..."
	@mkdir -p bin
	go build -o $(GRPC_BINARY) cmd/grpc/main.go

build: build-rest build-graphql build-grpc ## Build all servers

run-rest: ## Run REST API server
	go run cmd/rest/main.go

run-graphql: ## Run GraphQL API server
	go run cmd/graphql/main.go

run-grpc: ## Run gRPC API server
	go run cmd/grpc/main.go

air-rest: ## Run REST API server with hot reload
	air -c .air.toml

air: air-rest ## Alias for air-rest

test: ## Run tests
	go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...

test-coverage: test ## Run tests and show coverage
	go tool cover -html=coverage.txt -o coverage.html
	@echo "Coverage report generated: coverage.html"

lint: ## Run linters
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed. Run: brew install golangci-lint"; \
	fi

fmt: ## Format code
	go fmt ./...
	goimports -w .

clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf bin/
	rm -rf tmp/
	rm -f coverage.txt coverage.html
	go clean

# Docker commands
docker-up: ## Start Docker containers
	docker-compose up -d

docker-down: ## Stop Docker containers
	docker-compose down

docker-logs: ## Show Docker logs
	docker-compose logs -f

docker-rebuild: ## Rebuild and restart Docker containers
	docker-compose down
	docker-compose up -d --build

# Database migration commands
migrate-create: ## Create a new migration file (usage: make migrate-create name=create_todos_table)
	@if [ -z "$(name)" ]; then \
		echo "Error: name is required. Usage: make migrate-create name=create_todos_table"; \
		exit 1; \
	fi
	migrate create -ext sql -dir $(MIGRATION_DIR) -seq $(name)

migrate-up: ## Run all up migrations
	migrate -path $(MIGRATION_DIR) -database "postgresql://postgres:postgres@localhost:5432/todo_app?sslmode=disable" up

migrate-down: ## Rollback last migration
	migrate -path $(MIGRATION_DIR) -database "postgresql://postgres:postgres@localhost:5432/todo_app?sslmode=disable" down 1

migrate-force: ## Force migration version (usage: make migrate-force version=1)
	@if [ -z "$(version)" ]; then \
		echo "Error: version is required. Usage: make migrate-force version=1"; \
		exit 1; \
	fi
	migrate -path $(MIGRATION_DIR) -database "postgresql://postgres:postgres@localhost:5432/todo_app?sslmode=disable" force $(version)

migrate-version: ## Show current migration version
	migrate -path $(MIGRATION_DIR) -database "postgresql://postgres:postgres@localhost:5432/todo_app?sslmode=disable" version

# Swagger documentation
swagger: ## Generate Swagger documentation
	swag init -g cmd/rest/main.go -o api/openapi/docs

swagger-fmt: ## Format Swagger comments
	swag fmt

# GraphQL schema generation
graphql-gen: ## Generate GraphQL code from schema
	go run github.com/99designs/gqlgen generate

# Protocol Buffers
proto-gen: ## Generate Go code from proto files
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/proto/*.proto

# Development
dev: docker-up migrate-up air-rest ## Start development environment

# CI/CD helpers
ci-test: ## Run tests in CI environment
	go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...

ci-lint: ## Run linters in CI environment
	golangci-lint run --timeout=5m ./...
