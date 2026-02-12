.PHONY: build test clean lint fmt vet

BUILD_DIR=./bin

all: fmt vet test build

build:
	@echo "Building..."
	@go build -v ./...

test:
	@echo "Running tests..."
	@go test -v -race -cover ./...

clean:
	@echo "Cleaning..."
	@go clean
	@rm -rf $(BUILD_DIR)

lint:
	@echo "Linting..."
	@go vet ./...

fmt:
	@echo "Formatting..."
	@go fmt ./...

vet:
	@echo "Vetting..."
	@go vet ./...