-- +goose Up
-- create "channels" table
CREATE TABLE "channels" (
  "id" bigint NOT NULL,
  "owner_user_id" bigint NOT NULL,
  "handle" character varying(30) NOT NULL,
  "name" character varying(100) NOT NULL,
  "description" text NOT NULL DEFAULT '',
  "video_count" bigint NOT NULL DEFAULT 0,
  "version" bigint NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id")
);
-- create index "idx_channels_handle" to table: "channels"
CREATE UNIQUE INDEX "idx_channels_handle" ON "channels" ("handle");
-- create index "idx_channels_owner_user_id" to table: "channels"
CREATE INDEX "idx_channels_owner_user_id" ON "channels" ("owner_user_id");
-- create "videos" table
CREATE TABLE "videos" (
  "id" bigint NOT NULL,
  "channel_id" bigint NOT NULL,
  "channel_handle" character varying(30) NOT NULL,
  "channel_name" character varying(100) NOT NULL,
  "metadata" jsonb NOT NULL,
  "master_manifest_key" character varying(512) NOT NULL,
  "renditions" jsonb NOT NULL DEFAULT '[]',
  "published_at" timestamptz NOT NULL,
  "version" bigint NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id")
);
-- create index "idx_videos_channel_published" to table: "videos"
CREATE INDEX "idx_videos_channel_published" ON "videos" ("channel_id", "published_at" DESC);

-- +goose Down
-- reverse: create index "idx_videos_channel_published" to table: "videos"
DROP INDEX "idx_videos_channel_published";
-- reverse: create "videos" table
DROP TABLE "videos";
-- reverse: create index "idx_channels_owner_user_id" to table: "channels"
DROP INDEX "idx_channels_owner_user_id";
-- reverse: create index "idx_channels_handle" to table: "channels"
DROP INDEX "idx_channels_handle";
-- reverse: create "channels" table
DROP TABLE "channels";
