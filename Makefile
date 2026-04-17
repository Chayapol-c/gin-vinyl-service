# Variables
BINARY_NAME=gin-vinyl-api
MIGRATE_BINARY=migrate
BUILD_DIR=build

# Go commands
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOMOD=$(GOCMD) mod

.PHONY: all build clean test run deps migrate-up migrate-down help

all: build

build: ## Build the main application and migration tool
	@echo "Building binaries..."
	mkdir -p $(BUILD_DIR)
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	$(GOBUILD) -o $(BUILD_DIR)/$(MIGRATE_BINARY) cmd/migrate/main.go

run: build ## Build and run the main application
	@echo "Running $(BINARY_NAME)..."
	./$(BUILD_DIR)/$(BINARY_NAME)

test: ## Run all tests
	@echo "Running tests..."
	$(GOTEST) -v ./...

clean: ## Remove binaries and database file
	@echo "Cleaning up..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -f album.db

deps: ## Tidy and vendor dependencies
	@echo "Updating dependencies..."
	$(GOMOD) tidy
	$(GOMOD) vendor

migrate-up: build ## Run database migrations up
	@echo "Running migrations up..."
	./$(BUILD_DIR)/$(MIGRATE_BINARY) -cmd up

migrate-down: build ## Run database migrations down
	@echo "Running migrations down..."
	./$(BUILD_DIR)/$(MIGRATE_BINARY) -cmd down

help: ## Show this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'
