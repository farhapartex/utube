-- +goose Up
-- modify "users" table
ALTER TABLE "users" ADD COLUMN "is_active" boolean NOT NULL DEFAULT false, ADD COLUMN "activated_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "users" table
ALTER TABLE "users" DROP COLUMN "activated_at", DROP COLUMN "is_active";
