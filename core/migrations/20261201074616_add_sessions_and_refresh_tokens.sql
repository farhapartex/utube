-- +goose Up
-- modify "auth_sessions" table
ALTER TABLE "auth_sessions" ADD COLUMN "user_agent" character varying(512) NOT NULL DEFAULT '', ADD COLUMN "ip_address" character varying(45) NOT NULL DEFAULT '', ADD COLUMN "revoked_at" timestamptz NULL;
-- create "refresh_tokens" table
CREATE TABLE "refresh_tokens" (
  "id" bigserial NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "session_id" bigint NOT NULL,
  "token_hash" character(64) NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "used_at" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_refresh_tokens_session" FOREIGN KEY ("session_id") REFERENCES "auth_sessions" ("id") ON UPDATE CASCADE ON DELETE CASCADE
);
-- create index "idx_refresh_tokens_session_id" to table: "refresh_tokens"
CREATE INDEX "idx_refresh_tokens_session_id" ON "refresh_tokens" ("session_id");
-- create index "idx_refresh_tokens_token_hash" to table: "refresh_tokens"
CREATE UNIQUE INDEX "idx_refresh_tokens_token_hash" ON "refresh_tokens" ("token_hash");

-- +goose Down
-- reverse: create index "idx_refresh_tokens_token_hash" to table: "refresh_tokens"
DROP INDEX "idx_refresh_tokens_token_hash";
-- reverse: create index "idx_refresh_tokens_session_id" to table: "refresh_tokens"
DROP INDEX "idx_refresh_tokens_session_id";
-- reverse: create "refresh_tokens" table
DROP TABLE "refresh_tokens";
-- reverse: modify "auth_sessions" table
ALTER TABLE "auth_sessions" DROP COLUMN "revoked_at", DROP COLUMN "ip_address", DROP COLUMN "user_agent";
