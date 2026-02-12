.PHONY: build test run clean install lint

BUILD_DIR=./bin

all: build

build:
	@echo "Building..."
	@mkdir -p $(BUILD_DIR)
	go build -v ./...

test:
	@echo "Running tests..."
	go vet ./...
	go test -v -race ./...

lint:
	@if command -v golangci-lint >/dev/null; then \
		echo "Running linter..."; \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed, skipping..."; \
	fi

clean:
	@rm -rf $(BUILD_DIR)
	go clean

.DEFAULT_GOAL := build
