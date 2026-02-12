.PHONY: build test run clean install lint

BINARY_NAME=cost-attribution-engine

all: build

build:
	@echo "Building..."
	go build -o $(BINARY_NAME) .
	@echo "Build complete"

test:
	@echo "Running tests..."
	go test -v ./...

run:
	@echo "Running..."
	go run .

clean:
	@echo "Cleaning..."
	go clean
	rm -f $(BINARY_NAME)

install:
	@echo "Installing dependencies..."
	go mod download

lint:
	@echo "Running linters..."
	go vet ./...

.DEFAULT_GOAL := build
