-- +goose Up
-- Add webhook subscriptions for item CRUD events.
create table if not exists webhooks
(
    id uuid not null
    primary key,
    created_at datetime not null,
    updated_at datetime not null,
    user_id uuid not null
    constraint webhooks_users_webhooks
    references users
    on delete cascade,
    group_id uuid not null
    constraint webhooks_groups_webhooks
    references groups
    on delete cascade,
    name text not null
    check (length(name) <= 255 and length(name) > 0),
    url text not null
    check (length(url) <= 2083 and length(url) > 0),
    events text not null
    default '[]',
    is_active boolean not null
    default true,
    secret text
    check (secret is null or length(secret) <= 255)
);

create index if not exists webhooks_user_id
on webhooks (user_id);

create index if not exists webhooks_user_id_is_active
on webhooks (user_id, is_active);

create index if not exists webhooks_group_id
on webhooks (group_id);

create index if not exists webhooks_group_id_is_active
on webhooks (group_id, is_active);

-- +goose Down
drop table if exists webhooks;
