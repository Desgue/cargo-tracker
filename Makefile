.PHONY: build run clean mock

BINARY_NAME=cargo-tracker
BUILD_DIR=bin

build:
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/api

run: build
	@./$(BUILD_DIR)/$(BINARY_NAME)

clean:
	@rm -rf $(BUILD_DIR)

mock:
	@mockery
