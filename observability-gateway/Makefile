.PHONY: build test run clean install lint

BUILD_DIR=./bin
BINARY_NAME=observability-gateway

all: build

build:
	@echo "Building..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./...

test:
	@echo "Running tests..."
	go test -v ./...

clean:
	@rm -rf $(BUILD_DIR)
	go clean

lint:
	@echo "Linting..."
	go vet ./...

.DEFAULT_GOAL := build