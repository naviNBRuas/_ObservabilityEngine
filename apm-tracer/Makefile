.PHONY: build test run clean install lint

BUILD_DIR=./bin

all: build

build:
	@echo "Building..."
	@mkdir -p $(BUILD_DIR)
	go build -v ./...

test:
	@echo "Running tests..."
	go test -v ./...

lint:
	@echo "Linting..."
	go vet ./...

clean:
	@rm -rf $(BUILD_DIR)

.DEFAULT_GOAL := build
