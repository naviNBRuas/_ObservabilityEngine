.PHONY: build test run clean install lint generate

BUILD_DIR=./bin
SRC_DIR=./src

all: generate build

generate:
	@echo "Generating BPF..."
	@go generate ./...

build:
	@echo "Building..."
	@mkdir -p $(BUILD_DIR)
	@go build ./...
	@echo "Build complete"

test:
	@echo "Running tests..."
	@go test -v ./...

run:
	@echo "Running..."
	@$(BUILD_DIR)/ebpf-monitor

clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -f *bpfel*.go *bpfel*.o

install:
	@echo "Installing dependencies..."
	@go mod download

lint:
	@echo "Running linters..."
	@go vet ./...

.DEFAULT_GOAL := all