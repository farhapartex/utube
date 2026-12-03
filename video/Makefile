-include .env
export

APP_NAME    := video
MIGRATE_PKG := ./cmd/migrate

include ../make/go-service.mk

.PHONY: check-db migrate-diff migrate-new migrate-hash migrate-up migrate-down migrate-status

check-db:
	@case "$(db)" in write|read) ;; *) echo "db is required: db=write or db=read" && exit 1 ;; esac

# usage: make migrate-diff db=write name=create_channels
migrate-diff: check-db
	@test -n "$(name)" || (echo "name is required: make migrate-diff db=$(db) name=<migration_name>" && exit 1)
	atlas migrate diff $(name) --env $(db)

# empty migration for hand-written SQL such as data backfills
migrate-new: check-db
	@test -n "$(name)" || (echo "name is required: make migrate-new db=$(db) name=<migration_name>" && exit 1)
	atlas migrate new $(name) --env $(db)

# run after hand-editing a migration file to refresh atlas.sum
migrate-hash: check-db
	atlas migrate hash --env $(db)

# up and status run on both databases unless db is given
migrate-up:
	go run $(MIGRATE_PKG) up $(db)

migrate-status:
	go run $(MIGRATE_PKG) status $(db)

migrate-down: check-db
	go run $(MIGRATE_PKG) down $(db)
