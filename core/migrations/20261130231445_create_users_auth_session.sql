-- +goose Up
-- create "users" table
CREATE TABLE "users" (
  "id" bigserial NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "name" character varying(100) NOT NULL,
  "email" character varying(255) NOT NULL,
  "password" character varying(255) NOT NULL,
  "joined_at" timestamptz NOT NULL,
  PRIMARY KEY ("id")
);
-- create index "idx_users_email" to table: "users"
CREATE UNIQUE INDEX "idx_users_email" ON "users" ("email");
-- create "auth_sessions" table
CREATE TABLE "auth_sessions" (
  "id" bigserial NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "user_id" bigint NOT NULL,
  "login_at" timestamptz NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_auth_sessions_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE CASCADE ON DELETE CASCADE
);
-- create index "idx_auth_sessions_user_id" to table: "auth_sessions"
CREATE INDEX "idx_auth_sessions_user_id" ON "auth_sessions" ("user_id");

-- +goose Down
-- reverse: create index "idx_auth_sessions_user_id" to table: "auth_sessions"
DROP INDEX "idx_auth_sessions_user_id";
-- reverse: create "auth_sessions" table
DROP TABLE "auth_sessions";
-- reverse: create index "idx_users_email" to table: "users"
DROP INDEX "idx_users_email";
-- reverse: create "users" table
DROP TABLE "users";
