.PHONY: help build run test clean docker-build docker-up docker-down migrate-up migrate-down lint fmt vet coverage

# Variables
APP_NAME=go-microservice
BINARY_NAME=server
DOCKER_IMAGE=$(APP_NAME):latest
GO=go
GOFLAGS=-v

help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	@echo "Building $(APP_NAME)..."
	$(GO) build $(GOFLAGS) -o ./bin/$(BINARY_NAME) ./cmd/server

run: ## Run the application locally
	@echo "Running $(APP_NAME)..."
	$(GO) run ./cmd/server/main.go

test: ## Run tests
	@echo "Running tests..."
	$(GO) test -v -race -coverprofile=coverage.out ./...

coverage: test ## Generate test coverage report
	@echo "Generating coverage report..."
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

lint: ## Run linter
	@echo "Running linter..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed. Install from https://golangci-lint.run/usage/install/" && exit 1)
	golangci-lint run --timeout 5m

fmt: ## Format code
	@echo "Formatting code..."
	$(GO) fmt ./...

vet: ## Run go vet
	@echo "Running go vet..."
	$(GO) vet ./...

clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf ./bin
	rm -f coverage.out coverage.html

tidy: ## Tidy go modules
	@echo "Tidying go modules..."
	$(GO) mod tidy

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .

docker-up: ## Start all services with docker-compose
	@echo "Starting services..."
	docker-compose up -d

docker-down: ## Stop all services
	@echo "Stopping services..."
	docker-compose down

docker-logs: ## View logs from all services
	docker-compose logs -f

docker-restart: docker-down docker-up ## Restart all services

migrate-create: ## Create a new migration (usage: make migrate-create NAME=migration_name)
	@if [ -z "$(NAME)" ]; then echo "Please provide NAME=migration_name"; exit 1; fi
	@echo "Creating migration $(NAME)..."
	@mkdir -p migrations
	@TIMESTAMP=$$(date +%s); \
	touch migrations/$${TIMESTAMP}_$(NAME).up.sql; \
	touch migrations/$${TIMESTAMP}_$(NAME).down.sql; \
	echo "Created migrations/$${TIMESTAMP}_$(NAME).up.sql"; \
	echo "Created migrations/$${TIMESTAMP}_$(NAME).down.sql"

install-tools: ## Install development tools
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	$(GO) mod download

all: clean fmt vet lint test build ## Run all checks and build
