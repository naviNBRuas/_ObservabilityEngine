.PHONY: build test run clean install lint

# Build configuration
BINARY_NAME=alert-fatigue-reducer
BUILD_DIR=./bin

all: test build

build:
	@echo "Building library..."
	go build ./...

test:
	@echo "Running tests..."
	go test -v ./...

clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@rm -rf coverage/

install:
	@echo "Installing dependencies..."
	go mod tidy

lint:
	@echo "Running linters..."
	go vet ./...