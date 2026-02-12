.PHONY: build test run clean install lint

BUILD_DIR=./bin

all: build

build:
	@echo "Building..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/profiler ./...
	@echo "Build complete"

test:
	@echo "Running tests..."
	go test -v ./...

run:
	@echo "Running..."

clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)

install:
	@echo "Installing dependencies..."
	go mod tidy

lint:
	@echo "Running linters..."
	go vet ./...

.DEFAULT_GOAL := build