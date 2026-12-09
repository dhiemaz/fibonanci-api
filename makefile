APP_NAME := fibonacci-api
CMD_PATH := ./cmd
IMAGE_NAME ?= fibonacci-api
IMAGE_TAG ?= latest

.PHONY: build run test clean generate docker-build docker-run

# Build executable
build:
	@echo "Building application $(APP_NAME)..."
	@go build -o $(APP_NAME) $(CMD_PATH)

# Run application
run:
	@echo "Starting $(APP_NAME)..."
	@go run $(CMD_PATH)

# Execute tests
test:
	@echo "Run test $(APP_NAME)..."
	@go test -v ./...

# Generate test coverage
coverage:
	@echo "Run test with coverage $(APP_NAME)..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out

# Generate Go code from OpenAPI specification
generate:
	@echo "Generating openapi specification..."
	@oapi-codegen -config api/oapi-codegen.yaml api/openapi.yaml

# Build Docker image
docker-build:
	@echo "Building docker $(APP_NAME)..."
	@docker build -t $(IMAGE_NAME):$(IMAGE_TAG) .

# Run Docker container
docker-run:
	@echo "Running docker $(APP_NAME)..."
	@docker run --rm \
		--name $(APP_NAME) \
		-p 8080:8080 \
		$(IMAGE_NAME):$(IMAGE_TAG)

# Clean generated artifacts
clean:
	@echo "Cleaning all artifacts $(APP_NAME)..."
	@rm -f $(APP_NAME) coverage.out

# Build and test
all: test build