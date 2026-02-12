.PHONY: build test run clean install lint

# Build configuration
BINARY_NAME=metrics-pipeline
BUILD_DIR=./bin
SRC_DIR=./cmd/pipeline

all: build

build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(SRC_DIR)/main.go
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

test:
	@echo "Running tests..."
	go test -v -race ./...

run:
	@echo "Running $(BINARY_NAME)..."
	go run $(SRC_DIR)/main.go

clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@rm -rf coverage/

install:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

lint:
	@echo "Running linters..."
	go vet ./...

.DEFAULT_GOAL := build
