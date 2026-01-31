# Makefile for basic-crud-go
#
# Makefiles provide a way to automate common commands.
# Usage: make <target>
#
# Common targets:
#   make run      - Run the application
#   make build    - Build the binary
#   make test     - Run tests
#   make help     - Show all targets

# Variables
BINARY_NAME=server
MAIN_FILE=main.go

# Go commands
GOCMD=go
GOBUILD=$(GOCMD) build
GORUN=$(GOCMD) run
GOTEST=$(GOCMD) test
GOFMT=$(GOCMD) fmt
GOVET=$(GOCMD) vet
GOMOD=$(GOCMD) mod

# Default target
.DEFAULT_GOAL := help

## help: Show this help message
.PHONY: help
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'

## run: Run the application
.PHONY: run
run:
	$(GORUN) $(MAIN_FILE)

## build: Build the binary
.PHONY: build
build:
	$(GOBUILD) -o $(BINARY_NAME) $(MAIN_FILE)

## test: Run all tests
.PHONY: test
test:
	$(GOTEST) -v ./...

## test-cover: Run tests with coverage
.PHONY: test-cover
test-cover:
	$(GOTEST) -cover -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## fmt: Format code
.PHONY: fmt
fmt:
	$(GOFMT) ./...

## vet: Run go vet
.PHONY: vet
vet:
	$(GOVET) ./...

## lint: Run fmt and vet
.PHONY: lint
lint: fmt vet

## tidy: Tidy and verify dependencies
.PHONY: tidy
tidy:
	$(GOMOD) tidy
	$(GOMOD) verify

## clean: Clean build artifacts
.PHONY: clean
clean:
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html

## all: Run lint, test, and build
.PHONY: all
all: lint test build

# ============================================================================
# API Testing Examples
# ============================================================================

## api-health: Test health endpoint
.PHONY: api-health
api-health:
	curl -s http://localhost:8080/health | jq .

## api-list: List all users
.PHONY: api-list
api-list:
	curl -s http://localhost:8080/users | jq .

## api-create: Create a test user
.PHONY: api-create
api-create:
	curl -s -X POST http://localhost:8080/users \
		-H "Content-Type: application/json" \
		-d '{"name": "Test User", "email": "test@example.com"}' | jq .

## api-get: Get user by ID (usage: make api-get ID=1)
.PHONY: api-get
api-get:
	curl -s http://localhost:8080/users/$(ID) | jq .

## api-update: Update user (usage: make api-update ID=1)
.PHONY: api-update
api-update:
	curl -s -X PUT http://localhost:8080/users/$(ID) \
		-H "Content-Type: application/json" \
		-d '{"name": "Updated User", "email": "updated@example.com"}' | jq .

## api-delete: Delete user (usage: make api-delete ID=1)
.PHONY: api-delete
api-delete:
	curl -s -X DELETE http://localhost:8080/users/$(ID)
	@echo "User $(ID) deleted"
