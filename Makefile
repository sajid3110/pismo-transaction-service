.PHONY: build test deps run migrate swagger clean lint coverage

BINARY_NAME := service
BUILD_DIR := bin
MAIN_PKG := ./cmd/service
GOBIN := $(shell go env GOPATH)/bin
export PATH := $(GOBIN):$(PATH)
SWAG ?= $(GOBIN)/swag
APP_ENV ?= dev

build: swagger
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PKG)

test:
	go test ./... -count=1 -race

coverage:
	go test ./... -count=1 -coverprofile=coverage.out -covermode=atomic
	go tool cover -func=coverage.out

lint:
	golangci-lint run ./...

deps:
	go mod download
	go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

run: build
	APP_ENV=$(APP_ENV) ./scripts/run.sh

migrate:
	chmod +x scripts/migrate.sh
	APP_ENV=$(APP_ENV) ./scripts/migrate.sh up

swagger:
	$(SWAG) init -g main.go -o docs/swagger --parseInternal --dir cmd/service,internal/handlers,internal/domain/account,internal/domain/transaction,internal/domain/health,internal/http --parseDependency

clean:
	rm -rf $(BUILD_DIR) docs/swagger coverage.out
