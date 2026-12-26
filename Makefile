.PHONY: help build test lint fmt

GOFUMPT ?= go run mvdan.cc/gofumpt@v0.12.0
GOLANGCI ?= go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.13.0

.DEFAULT_GOAL := help

## help: Display this help message
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## /  /'

## build: Build the CLI into bin/
build:
	@CGO_ENABLED=0 go build -o bin/bmail ./cmd/bmail

## test: go vet, then every test with the race detector
test:
	@go vet ./...
	@go test -race ./...

## lint: golangci-lint with .golangci.yml, must be clean
lint:
	@$(GOLANGCI) run

## fmt: gofumpt everything
fmt:
	@$(GOFUMPT) -w .
