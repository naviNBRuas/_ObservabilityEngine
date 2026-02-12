.PHONY: build test clean

BUILD_DIR=./bin

all: build

build:
	@echo "Building..."
	@mkdir -p $(BUILD_DIR)
	go build -v ./...

test:
	@echo "Running tests..."
	go test -v ./...

clean:
	@rm -rf $(BUILD_DIR)
