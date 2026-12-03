-- +goose Up
-- create "channels" table
CREATE TABLE "channels" (
  "id" bigserial NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "owner_user_id" bigint NOT NULL,
  "handle" character varying(30) NOT NULL,
  "name" character varying(100) NOT NULL,
  "description" text NOT NULL DEFAULT '',
  "version" bigint NOT NULL DEFAULT 1,
  PRIMARY KEY ("id")
);
-- create index "idx_channels_handle" to table: "channels"
CREATE UNIQUE INDEX "idx_channels_handle" ON "channels" ("handle");
-- create index "idx_channels_owner_user_id" to table: "channels"
CREATE UNIQUE INDEX "idx_channels_owner_user_id" ON "channels" ("owner_user_id");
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
-- create "videos" table
CREATE TABLE "videos" (
  "id" bigserial NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "channel_id" bigint NOT NULL,
  "title" character varying(100) NOT NULL,
  "description" text NOT NULL DEFAULT '',
  "status" character varying(20) NOT NULL DEFAULT 'draft',
  "raw_object_key" character varying(512) NOT NULL,
  "raw_content_type" character varying(100) NOT NULL DEFAULT '',
  "raw_size_bytes" bigint NULL,
  "uploaded_at" timestamptz NULL,
  "failure_reason" text NOT NULL DEFAULT '',
  "version" bigint NOT NULL DEFAULT 1,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_videos_channel" FOREIGN KEY ("channel_id") REFERENCES "channels" ("id") ON UPDATE CASCADE ON DELETE CASCADE,
  CONSTRAINT "chk_videos_status" CHECK ((status)::text = ANY ((ARRAY['draft'::character varying, 'uploaded'::character varying, 'processing'::character varying, 'ready'::character varying, 'failed'::character varying])::text[]))
);
-- create index "idx_videos_channel_id" to table: "videos"
CREATE INDEX "idx_videos_channel_id" ON "videos" ("channel_id");
-- create "processed_videos" table
CREATE TABLE "processed_videos" (
  "id" bigserial NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "video_id" bigint NOT NULL,
  "master_manifest_key" character varying(512) NOT NULL,
  "thumbnail_key" character varying(512) NOT NULL DEFAULT '',
  "duration_ms" bigint NOT NULL,
  "renditions" jsonb NOT NULL DEFAULT '[]',
  "processed_at" timestamptz NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_processed_videos_video" FOREIGN KEY ("video_id") REFERENCES "videos" ("id") ON UPDATE CASCADE ON DELETE CASCADE
);
-- create index "idx_processed_videos_video_id" to table: "processed_videos"
CREATE UNIQUE INDEX "idx_processed_videos_video_id" ON "processed_videos" ("video_id");

-- +goose Down
-- reverse: create index "idx_processed_videos_video_id" to table: "processed_videos"
DROP INDEX "idx_processed_videos_video_id";
-- reverse: create "processed_videos" table
DROP TABLE "processed_videos";
-- reverse: create index "idx_videos_channel_id" to table: "videos"
DROP INDEX "idx_videos_channel_id";
-- reverse: create "videos" table
DROP TABLE "videos";
-- reverse: create index "idx_outbox_events_published_at" to table: "outbox_events"
DROP INDEX "idx_outbox_events_published_at";
-- reverse: create index "idx_outbox_events_pending" to table: "outbox_events"
DROP INDEX "idx_outbox_events_pending";
-- reverse: create index "idx_outbox_events_event_id" to table: "outbox_events"
DROP INDEX "idx_outbox_events_event_id";
-- reverse: create "outbox_events" table
DROP TABLE "outbox_events";
-- reverse: create index "idx_channels_owner_user_id" to table: "channels"
DROP INDEX "idx_channels_owner_user_id";
-- reverse: create index "idx_channels_handle" to table: "channels"
DROP INDEX "idx_channels_handle";
-- reverse: create "channels" table
DROP TABLE "channels";
