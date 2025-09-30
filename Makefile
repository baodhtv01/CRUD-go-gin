# Makefile for CRUD Go Gin project

.PHONY: help build run test clean docker-build docker-run docker-stop swagger deps

# Default target
help:
	@echo "Available commands:"
	@echo "  deps          - Download and tidy dependencies"
	@echo "  swagger       - Generate swagger documentation"
	@echo "  build         - Build the application"
	@echo "  run           - Run the application"
	@echo "  test          - Run tests"
	@echo "  clean         - Clean build artifacts"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Run with Docker Compose"
	@echo "  docker-stop   - Stop Docker Compose"
	@echo "  docker-logs   - View Docker logs"

# Download dependencies
deps:
	go mod download
	go mod tidy

# Generate swagger documentation
swagger:
	@if ! command -v swag &> /dev/null; then \
		echo "Installing swag..."; \
		go install github.com/swaggo/swag/cmd/swag@latest; \
	fi
	swag init

# Build the application
build: deps
	go build -o main .

# Run the application
run: deps
	go run main.go

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -f main
	rm -rf logs/
	go clean

# Build Docker image
docker-build:
	docker-compose build

# Run with Docker Compose
docker-run:
	docker-compose up --build

# Run in background
docker-run-bg:
	docker-compose up --build -d

# Stop Docker Compose
docker-stop:
	docker-compose down

# View Docker logs
docker-logs:
	docker-compose logs -f

# Clean Docker resources
docker-clean:
	docker-compose down -v --rmi all --remove-orphans

# Development setup
dev-setup: deps swagger
	@echo "Development environment is ready!"
	@echo "Run 'make run' to start the server"

# Production setup
prod-setup: deps swagger build
	@echo "Production build is ready!"
	@echo "Run './main' to start the server"