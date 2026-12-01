-- +goose Up
-- create "outbox_events" table
CREATE TABLE "outbox_events" (
  "id" bigserial NOT NULL,
  "event_id" uuid NOT NULL,
  "topic" character varying(255) NOT NULL,
  "message_key" character varying(255) NOT NULL,
  "event_type" character varying(255) NOT NULL,
  "payload" jsonb NOT NULL,
  "attempts" bigint NOT NULL DEFAULT 0,
  "last_error" text NOT NULL DEFAULT '',
  "created_at" timestamptz NOT NULL,
  "published_at" timestamptz NULL,
  PRIMARY KEY ("id")
);
-- create index "idx_outbox_events_event_id" to table: "outbox_events"
CREATE UNIQUE INDEX "idx_outbox_events_event_id" ON "outbox_events" ("event_id");
-- create index "idx_outbox_events_pending" to table: "outbox_events"
CREATE INDEX "idx_outbox_events_pending" ON "outbox_events" ("id") WHERE (published_at IS NULL);
-- create index "idx_outbox_events_published_at" to table: "outbox_events"
CREATE INDEX "idx_outbox_events_published_at" ON "outbox_events" ("published_at");

-- +goose Down
-- reverse: create index "idx_outbox_events_published_at" to table: "outbox_events"
DROP INDEX "idx_outbox_events_published_at";
-- reverse: create index "idx_outbox_events_pending" to table: "outbox_events"
DROP INDEX "idx_outbox_events_pending";
-- reverse: create index "idx_outbox_events_event_id" to table: "outbox_events"
DROP INDEX "idx_outbox_events_event_id";
-- reverse: create "outbox_events" table
DROP TABLE "outbox_events";
