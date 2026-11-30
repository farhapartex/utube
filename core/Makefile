-include .env
export

APP_NAME   := core
BIN_DIR    := bin
MAIN_PKG   := ./cmd/server
MIGRATE_PKG := ./cmd/migrate
ATLAS_ENV  ?= local

.PHONY: help run build test cover lint fmt vet tidy clean swagger migrate-diff migrate-new migrate-hash migrate-lint migrate-up migrate-down migrate-status

help:
	@grep -E '^[a-zA-Z_-]+:' $(MAKEFILE_LIST) | cut -d: -f1 | sort

run: swagger
	go run $(MAIN_PKG)

build: swagger
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/$(APP_NAME) $(MAIN_PKG)

test:
	go test -race -count=1 ./...

cover:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint:
	golangci-lint run ./...

fmt:
	gofmt -s -w .

vet:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -rf $(BIN_DIR) coverage.out coverage.html

swagger:
	go tool swag fmt
	go tool swag init -g cmd/server/main.go -o docs --parseInternal

# usage: make migrate-diff name=create_users
migrate-diff:
	@test -n "$(name)" || (echo "name is required: make migrate-diff name=<migration_name>" && exit 1)
	atlas migrate diff $(name) --env $(ATLAS_ENV)

# empty migration for hand-written SQL such as data backfills
migrate-new:
	@test -n "$(name)" || (echo "name is required: make migrate-new name=<migration_name>" && exit 1)
	atlas migrate new $(name) --env $(ATLAS_ENV)

# run after hand-editing a migration file to refresh atlas.sum
migrate-hash:
	atlas migrate hash --env $(ATLAS_ENV)

migrate-lint:
	atlas migrate lint --env $(ATLAS_ENV) --latest 1

migrate-up:
	go run $(MIGRATE_PKG) up

migrate-down:
	go run $(MIGRATE_PKG) down

migrate-status:
	go run $(MIGRATE_PKG) status
