.PHONY: build test clean

BUILD_DIR=./bin
BINARY_NAME=incident-manager

all: build

build:
	@echo "Building..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) .

test:
	@echo "Running tests..."
	@go test -v .

clean:
	@rm -rf $(BUILD_DIR)

.DEFAULT_GOAL := build
