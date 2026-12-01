-- +goose Up
-- create "email_verification_tokens" table
CREATE TABLE "email_verification_tokens" (
  "id" bigserial NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "user_id" bigint NOT NULL,
  "token_hash" character(64) NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "used_at" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_email_verification_tokens_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE CASCADE ON DELETE CASCADE
);
-- create index "idx_email_verification_tokens_token_hash" to table: "email_verification_tokens"
CREATE UNIQUE INDEX "idx_email_verification_tokens_token_hash" ON "email_verification_tokens" ("token_hash");
-- create index "idx_email_verification_tokens_user_id" to table: "email_verification_tokens"
CREATE INDEX "idx_email_verification_tokens_user_id" ON "email_verification_tokens" ("user_id");

-- +goose Down
-- reverse: create index "idx_email_verification_tokens_user_id" to table: "email_verification_tokens"
DROP INDEX "idx_email_verification_tokens_user_id";
-- reverse: create index "idx_email_verification_tokens_token_hash" to table: "email_verification_tokens"
DROP INDEX "idx_email_verification_tokens_token_hash";
-- reverse: create "email_verification_tokens" table
DROP TABLE "email_verification_tokens";
