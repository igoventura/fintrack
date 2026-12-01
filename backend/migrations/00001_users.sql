-- +goose Up
-- Supabase identity mirror: one row per authenticated auth.users entry.
-- `supabase_id` is the JWT `sub`; auth.users stays owned by Supabase.
CREATE TABLE users (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    supabase_id  text NOT NULL UNIQUE,
    email        text NOT NULL UNIQUE,
    display_name text,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE users;
