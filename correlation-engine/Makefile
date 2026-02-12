.PHONY: build test clean lint

BUILD_DIR=./bin

all: build

build:
	@echo "Building..."
	@go build -v ./...

test:
	@echo "Running tests..."
	@go test -v -race -cover ./...

clean:
	@rm -rf $(BUILD_DIR)

lint:
	@echo "Linting..."
	@go vet ./...