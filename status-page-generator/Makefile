.PHONY: build test run clean install lint

BUILD_DIR=./bin
CMD_DIR=./cmd/status-page-server

all: build

build:
	@echo "Building..."
	@mkdir -p $(BUILD_DIR)
	@if [ -d "$(CMD_DIR)" ]; then go build -o $(BUILD_DIR)/server $(CMD_DIR); fi

test:
	@echo "Running tests..."
	@go test -v ./...

clean:
	@rm -rf $(BUILD_DIR)

.DEFAULT_GOAL := build