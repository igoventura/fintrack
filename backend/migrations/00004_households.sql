-- +goose Up
-- Households, memberships, and the deferred owner_household_id foreign keys on
-- accounts and categories (see docs/assets/database.md).
CREATE TABLE households (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text NOT NULL CHECK (btrim(name) <> ''),
    created_by uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE household_members (
    household_id uuid NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role         text NOT NULL CHECK (role IN ('owner', 'admin', 'member')),
    created_at   timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (household_id, user_id)
);

CREATE INDEX household_members_user_idx
    ON household_members (user_id);

-- Complete the deferred foreign keys from migrations 00002 and 00003.
-- ON DELETE CASCADE mirrors owner_user_id so that once a household has no
-- active shared accounts (enforced by the API before deleting), removing the
-- household cleans up any remaining soft-deleted accounts and categories.
ALTER TABLE accounts
    ADD CONSTRAINT accounts_owner_household_id_fkey
    FOREIGN KEY (owner_household_id) REFERENCES households (id) ON DELETE CASCADE;

ALTER TABLE categories
    ADD CONSTRAINT categories_owner_household_id_fkey
    FOREIGN KEY (owner_household_id) REFERENCES households (id) ON DELETE CASCADE;

-- +goose Down
ALTER TABLE categories DROP CONSTRAINT categories_owner_household_id_fkey;
ALTER TABLE accounts DROP CONSTRAINT accounts_owner_household_id_fkey;
DROP TABLE household_members;
DROP TABLE households;
