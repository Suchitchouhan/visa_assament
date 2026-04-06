.PHONY: help build run test clean docker-build docker-up docker-down migrate-up migrate-down

# Default target
.DEFAULT_GOAL := help

# Variables
APP_NAME=transaction-routine
BINARY_NAME=main
DB_PATH=./data/transactions.db

help: ## Display this help screen
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

build: ## Build the application
	@echo "Building application..."
	@CGO_ENABLED=1 go build -o bin/$(BINARY_NAME) ./cmd/api
	@echo "Build completed: bin/$(BINARY_NAME)"

run: build ## Build and run the application
	@echo "Running application..."
	@./bin/$(BINARY_NAME)

dev: ## Run the application in development mode
	@echo "Running in development mode..."
	@GIN_MODE=debug go run ./cmd/api/main.go

clean: ## Clean build artifacts and database
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -rf data/
	@echo "Clean completed"


##@ Testing

test: ## Run tests
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...
	@echo "Tests completed"

test-coverage: test ## Run tests with coverage report
	@echo "Generating coverage report..."
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

##@ Docker

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(APP_NAME):latest .
	@echo "Docker image built: $(APP_NAME):latest"

docker-up: ## Start application with Docker Compose
	@echo "Starting application with Docker Compose..."
	@docker-compose up -d
	@echo "Application started. Access at http://localhost:8080"

docker-down: ## Stop application with Docker Compose
	@echo "Stopping application..."
	@docker-compose down
	@echo "Application stopped"

docker-logs: ## View Docker Compose logs
	@docker-compose logs -f

docker-restart: docker-down docker-up ## Restart Docker Compose services

##@ Dependencies

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies downloaded"

deps-update: ## Update dependencies
	@echo "Updating dependencies..."
	@go get -u ./...
	@go mod tidy
	@echo "Dependencies updated"

##@ Code Quality

lint: ## Run linter (requires golangci-lint)
	@echo "Running linter..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Code formatted"

vet: ## Run go vet
	@echo "Running go vet..."
	@go vet ./...
	@echo "Vet completed"

##@ Utilities

check: fmt vet lint test ## Run all checks (format, vet, lint, test)

install: ## Install the application
	@echo "Installing application..."
	@go install ./cmd/api
	@echo "Installation completed"
