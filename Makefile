.PHONY: all build test lint clean docker run-daemon run-api dev-frontend

# Build variables
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
LDFLAGS := -ldflags "-X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)"

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOCLEAN := $(GOCMD) clean
GOMOD := $(GOCMD) mod

# Binary names
DAEMON_BINARY := bin/dockup-daemon
API_BINARY := bin/dockup-api

all: build

## Build

build: build-daemon build-api

build-daemon:
	@echo "Building daemon..."
	$(GOBUILD) $(LDFLAGS) -o $(DAEMON_BINARY) ./cmd/daemon

build-api:
	@echo "Building API server..."
	$(GOBUILD) $(LDFLAGS) -o $(API_BINARY) ./cmd/api

## Test

test:
	@echo "Running unit tests..."
	$(GOTEST) -v ./tests/unit/...

test-integration:
	@echo "Running integration tests..."
	$(GOTEST) -v -tags=integration ./tests/integration/...

test-all: test test-integration

test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

## Lint

lint:
	@echo "Running linters..."
	golangci-lint run ./...

## Development

dev-daemon: build-daemon
	./$(DAEMON_BINARY) --config config/config.example.yaml --debug

dev-api: build-api
	./$(API_BINARY) --config config/config.example.yaml --debug

dev-frontend:
	cd web && npm run dev

## Docker

docker-build:
	@echo "Building Docker images..."
	docker build -t dockup/daemon --target daemon .
	docker build -t dockup/api --target api .

docker-push:
	docker push dockup/daemon
	docker push dockup/api

docker-compose-up:
	docker-compose up -d

docker-compose-down:
	docker-compose down

docker-compose-logs:
	docker-compose logs -f

## Dependencies

deps:
	$(GOMOD) download
	$(GOMOD) tidy

deps-upgrade:
	$(GOMOD) tidy
	$(GOGET) -u ./...

frontend-deps:
	cd web && npm install

## Clean

clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf bin/
	rm -f coverage.out coverage.html
	rm -rf web/dist/

clean-docker:
	docker-compose down -v --rmi local

## Help

help:
	@echo "Dockup - Docker Auto-Update System"
	@echo ""
	@echo "Usage:"
	@echo "  make build          Build all binaries"
	@echo "  make build-daemon   Build daemon binary"
	@echo "  make build-api      Build API server binary"
	@echo "  make test           Run unit tests"
	@echo "  make test-all       Run all tests"
	@echo "  make lint           Run linters"
	@echo "  make dev-daemon     Run daemon in development mode"
	@echo "  make dev-api        Run API server in development mode"
	@echo "  make dev-frontend   Run frontend in development mode"
	@echo "  make docker-build   Build Docker images"
	@echo "  make deps           Download dependencies"
	@echo "  make clean          Clean build artifacts"
	@echo ""
