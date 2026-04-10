.PHONY: build install clean test lint run dev

BINARY_NAME=voiceuniversal
VERSION=0.1.0
GOOS?=$(shell go env GOOS)
GOARCH?=$(shell go env GOARCH)
BUILD_DIR=./dist

# Build
build:
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/voiceuniversal

build/macos:
	GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-macos ./cmd/voiceuniversal

build/linux:
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/voiceuniversal

build/windows:
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/voiceuniversal

# Dev
dev:
	go run ./cmd/voiceuniversal

# Install
install: build
	cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/
	chmod +x /usr/local/bin/$(BINARY_NAME)

# Dependencies
deps:
	go mod tidy
	go get github.com/urfave/cli/v3@v3.2.0
	go get gopkg.in/yaml.v3@v3.0.1

# Test
test:
	go test ./...

# Clean
clean:
	rm -rf $(BUILD_DIR)

# Run specific command
run-voice:
	go run ./cmd/voiceuniversal voice

run-speak:
	go run ./cmd/voiceuniversal speak "Hello world"

# Cross-platform build all
build/all: build/macos build/linux build/windows

# Lint
lint:
	golangci-lint run ./...

# Format
fmt:
	go fmt ./...