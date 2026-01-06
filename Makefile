# ===========================================
# PDF Brasil - Makefile
# ===========================================
# Developer convenience commands

.PHONY: help install dev dev-api dev-web build build-api build-web \
        lint test clean docker-up docker-down docker-logs \
        migrate migrate-new migrate-down db-shell redis-shell \
        format check

# Default target
.DEFAULT_GOAL := help

# Colors for output
GREEN  := $(shell tput -Txterm setaf 2)
YELLOW := $(shell tput -Txterm setaf 3)
CYAN   := $(shell tput -Txterm setaf 6)
RESET  := $(shell tput -Txterm sgr0)

# ===========================================
# Help
# ===========================================
help: ## Show this help message
	@echo ''
	@echo '${CYAN}PDF Brasil - Development Commands${RESET}'
	@echo ''
	@echo 'Usage:'
	@echo '  ${YELLOW}make${RESET} ${GREEN}<target>${RESET}'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  ${YELLOW}%-15s${RESET} %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# ===========================================
# Installation
# ===========================================
install: ## Install all dependencies
	@echo "$(CYAN)Installing dependencies...$(RESET)"
	npm install
	cd apps/api && go mod download
	@echo "$(GREEN)Dependencies installed!$(RESET)"

# ===========================================
# Development
# ===========================================
dev: docker-up ## Start all services for development
	@echo "$(CYAN)Starting development servers...$(RESET)"
	npx nx run-many --target=dev --all --parallel

dev-api: docker-up ## Start only the Go API
	@echo "$(CYAN)Starting Go API...$(RESET)"
	cd apps/api && go run cmd/server/main.go

dev-web: ## Start only the Next.js frontend
	@echo "$(CYAN)Starting Next.js frontend...$(RESET)"
	npx nx dev web

dev-worker: docker-up ## Start only the Asynq worker
	@echo "$(CYAN)Starting Asynq worker...$(RESET)"
	cd apps/api && go run cmd/worker/main.go

# ===========================================
# Build
# ===========================================
build: ## Build all projects
	@echo "$(CYAN)Building all projects...$(RESET)"
	npx nx run-many --target=build --all

build-api: ## Build Go API
	@echo "$(CYAN)Building Go API...$(RESET)"
	npx nx build api

build-web: ## Build Next.js frontend
	@echo "$(CYAN)Building Next.js frontend...$(RESET)"
	npx nx build web

# ===========================================
# Quality
# ===========================================
lint: ## Run linters on all projects
	@echo "$(CYAN)Running linters...$(RESET)"
	npx nx run-many --target=lint --all

test: ## Run tests on all projects
	@echo "$(CYAN)Running tests...$(RESET)"
	npx nx run-many --target=test --all

format: ## Format code with Prettier
	@echo "$(CYAN)Formatting code...$(RESET)"
	npx prettier --write "**/*.{ts,tsx,js,jsx,json,md}"

check: lint test ## Run all checks (lint + test)

# ===========================================
# Docker
# ===========================================
docker-up: ## Start Docker services (PostgreSQL, Redis)
	@echo "$(CYAN)Starting Docker services...$(RESET)"
	docker-compose up -d
	@echo "$(GREEN)Docker services started!$(RESET)"
	@echo "  PostgreSQL: localhost:5432"
	@echo "  Redis: localhost:6379"

docker-down: ## Stop Docker services
	@echo "$(CYAN)Stopping Docker services...$(RESET)"
	docker-compose down

docker-logs: ## Show Docker logs
	docker-compose logs -f

docker-clean: ## Remove Docker volumes (WARNING: destroys data)
	@echo "$(YELLOW)WARNING: This will delete all data!$(RESET)"
	docker-compose down -v

# ===========================================
# Database
# ===========================================
migrate: ## Run database migrations
	@echo "$(CYAN)Running migrations...$(RESET)"
	cd apps/api && go run cmd/migrate/main.go up

migrate-new: ## Create a new migration (usage: make migrate-new name=create_users)
	@echo "$(CYAN)Creating new migration: $(name)$(RESET)"
	cd apps/api && go run cmd/migrate/main.go create $(name)

migrate-down: ## Rollback last migration
	@echo "$(CYAN)Rolling back migration...$(RESET)"
	cd apps/api && go run cmd/migrate/main.go down

db-shell: ## Open PostgreSQL shell
	docker exec -it pdfbrasil-postgres psql -U pdfbrasil -d pdfbrasil

redis-shell: ## Open Redis CLI
	docker exec -it pdfbrasil-redis redis-cli

# ===========================================
# Cleanup
# ===========================================
clean: ## Clean build artifacts and caches
	@echo "$(CYAN)Cleaning build artifacts...$(RESET)"
	rm -rf dist .next out node_modules/.cache
	npx nx reset
	@echo "$(GREEN)Cleaned!$(RESET)"

clean-all: clean docker-clean ## Clean everything (including Docker volumes)
	rm -rf node_modules
	cd apps/api && rm -rf vendor

# ===========================================
# Nx Commands
# ===========================================
nx-graph: ## Show project dependency graph
	npx nx graph

nx-affected: ## Show affected projects
	npx nx affected:graph

nx-reset: ## Reset Nx cache
	npx nx reset
