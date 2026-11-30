-include .env
export

APP_NAME   := core
BIN_DIR    := bin
MAIN_PKG   := ./cmd/server

.PHONY: help run build test cover lint fmt vet tidy clean swagger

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
