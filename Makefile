BINARY_NAME=prop-walk-processor
BUILD_DIR=bin

.PHONY: build build-arm64 run clean test

build:
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/processor

build-arm64:
	GOOS=linux GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 ./cmd/processor

run:
	go run ./cmd/processor

clean:
	rm -rf $(BUILD_DIR)

test:
	go test ./... -v
