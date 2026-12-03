-include .env
export

APP_NAME    := core
MIGRATE_PKG := ./cmd/migrate
ATLAS_ENV   ?= local

include ../make/go-service.mk

.PHONY: jwt-key swagger migrate-diff migrate-new migrate-hash migrate-lint migrate-up migrate-down migrate-status

run build: swagger

swagger:
	go tool swag fmt
	go tool swag init -g cmd/server/main.go -d ./,../pkg/health,../pkg/httpserver,../pkg/accesstoken -o docs --parseInternal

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

# prints a new Ed25519 signing key for JWT_SIGNING_KEY
jwt-key:
	@openssl rand -base64 32
