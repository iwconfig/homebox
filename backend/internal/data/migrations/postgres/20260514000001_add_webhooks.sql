-- +goose Up
-- Add webhook subscriptions for item CRUD events.
CREATE TABLE IF NOT EXISTS "webhooks" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "user_id" uuid NOT NULL,
    "group_id" uuid NOT NULL,
    "name" character varying(255) NOT NULL,
    "url" character varying(2083) NOT NULL,
    "events" jsonb NOT NULL DEFAULT '[]',
    "is_active" boolean NOT NULL DEFAULT true,
    "secret" character varying(255) NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "webhooks_users_webhooks" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
    CONSTRAINT "webhooks_groups_webhooks" FOREIGN KEY ("group_id") REFERENCES "groups" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS "webhooks_user_id" ON "webhooks" ("user_id");
CREATE INDEX IF NOT EXISTS "webhooks_user_id_is_active" ON "webhooks" ("user_id", "is_active");
CREATE INDEX IF NOT EXISTS "webhooks_group_id" ON "webhooks" ("group_id");
CREATE INDEX IF NOT EXISTS "webhooks_group_id_is_active" ON "webhooks" ("group_id", "is_active");

-- +goose Down
DROP TABLE IF EXISTS "webhooks";
