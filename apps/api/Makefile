# ===========================================
# PDF Brasil API - Go Makefile
# ===========================================

.PHONY: run run-server run-worker build test lint tidy clean

# Default target
.DEFAULT_GOAL := run-server

# ===========================================
# Development
# ===========================================
run-server: ## Run the API server
	go run cmd/server/main.go

run-worker: ## Run the Asynq worker
	go run cmd/worker/main.go

# ===========================================
# Build
# ===========================================
build: ## Build both server and worker
	@mkdir -p ../../dist/apps/api
	go build -o ../../dist/apps/api/server cmd/server/main.go
	go build -o ../../dist/apps/api/worker cmd/worker/main.go

build-server: ## Build only the server
	@mkdir -p ../../dist/apps/api
	go build -o ../../dist/apps/api/server cmd/server/main.go

build-worker: ## Build only the worker
	@mkdir -p ../../dist/apps/api
	go build -o ../../dist/apps/api/worker cmd/worker/main.go

# ===========================================
# Quality
# ===========================================
test: ## Run tests
	go test -v ./...

test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint: ## Run linter
	golangci-lint run ./...

# ===========================================
# Dependencies
# ===========================================
tidy: ## Tidy go modules
	go mod tidy

download: ## Download dependencies
	go mod download

vendor: ## Create vendor directory
	go mod vendor

# ===========================================
# Cleanup
# ===========================================
clean: ## Clean build artifacts
	rm -rf ../../dist/apps/api
	rm -f coverage.out coverage.html
