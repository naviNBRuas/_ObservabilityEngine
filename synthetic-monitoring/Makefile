.PHONY: build test run clean install lint

BUILD_DIR=./bin

all: build

build:
	@echo "Building..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/synthetic-monitor ./monitor.go

test:
	@echo "Running tests..."
	go test -v ./...

clean:
	@rm -rf $(BUILD_DIR)

.DEFAULT_GOAL := build