.PHONY: proto clean build run test docker-build docker-run

# Variables
PROTO_DIR := proto
PROTO_FILES := $(wildcard $(PROTO_DIR)/*.proto)
GO_OUT := .

# Default target
all: proto build

# Generate protobuf code
proto:
	@echo "Generating protobuf code..."
	@protoc --go_out=$(GO_OUT) --go_opt=paths=source_relative \
		--go-grpc_out=$(GO_OUT) --go-grpc_opt=paths=source_relative \
		$(PROTO_FILES)

# Clean generated files
clean:
	@echo "Cleaning generated files..."
	@find . -name "*.pb.go" -delete
	@go clean

# Build the application
build: proto
	@echo "Building application..."
	@go build -o bin/server ./cmd/server

# Run the application
run: build
	@echo "Starting server..."
	@./bin/server

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	@docker build -t go-grpc-microservice .

# Run with Docker Compose
docker-up:
	@echo "Starting services with Docker Compose..."
	@docker-compose up -d

# Stop Docker Compose services
docker-down:
	@echo "Stopping services..."
	@docker-compose down

# View logs
logs:
	@docker-compose logs -f

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Lint code (requires golangci-lint)
lint:
	@echo "Linting code..."
	@golangci-lint run

# Database migrations (requires migrate tool)
migrate-up:
	@echo "Running database migrations..."
	@migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	@echo "Rolling back database migrations..."
	@migrate -path migrations -database "$(DB_URL)" down

# Help
help:
	@echo "Available targets:"
	@echo "  proto       - Generate protobuf code"
	@echo "  build       - Build the application"
	@echo "  run         - Run the application"
	@echo "  test        - Run tests"
	@echo "  clean       - Clean generated files"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-up   - Start services with Docker Compose"
	@echo "  docker-down - Stop Docker Compose services"
	@echo "  logs        - View service logs"
	@echo "  deps        - Install dependencies"
	@echo "  fmt         - Format code"
	@echo "  lint        - Lint code"
	@echo "  migrate-up  - Run database migrations"
	@echo "  migrate-down - Roll back migrations"
