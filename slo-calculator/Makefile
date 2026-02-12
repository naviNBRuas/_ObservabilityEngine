.PHONY: build test run clean lint

BUILD_DIR=./bin
SERVER_BIN=$(BUILD_DIR)/server

all: build

build:
	@echo "Building server..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(SERVER_BIN) ./cmd/server
	@echo "Build complete: $(SERVER_BIN)"

test:
	@echo "Running tests..."
	go test -v ./...

run: build
	@echo "Running server..."
	$(SERVER_BIN)

clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)

lint:
	@echo "Running vet..."
	go vet ./...