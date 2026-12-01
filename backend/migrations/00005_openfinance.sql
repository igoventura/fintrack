-- +goose Up
-- Open finance connections, investments, and account connection traceability (Part 05).
CREATE TABLE connections (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    provider           text NOT NULL DEFAULT 'malvo' CHECK (btrim(provider) <> ''),
    external_item_id   text NOT NULL UNIQUE,
    institution_name   text,
    owner_type         text NOT NULL DEFAULT 'user' CHECK (owner_type IN ('user', 'household')),
    owner_user_id      uuid REFERENCES users (id) ON DELETE CASCADE,
    owner_household_id uuid REFERENCES households (id) ON DELETE CASCADE,
    status             text NOT NULL DEFAULT 'connected' CHECK (status IN (
                           'connected', 'syncing', 'error', 'disconnected')),
    last_synced_at     timestamptz,
    disconnected_at    timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT connections_owner_exclusive CHECK (
        (owner_type = 'user' AND owner_user_id IS NOT NULL AND owner_household_id IS NULL)
        OR
        (owner_type = 'household' AND owner_household_id IS NOT NULL AND owner_user_id IS NULL)
    )
);

CREATE INDEX connections_user_id_idx ON connections (user_id);

ALTER TABLE accounts
    ADD COLUMN connection_id uuid REFERENCES connections (id) ON DELETE SET NULL;

CREATE INDEX accounts_connection_id_idx
    ON accounts (connection_id)
    WHERE connection_id IS NOT NULL AND deleted_at IS NULL;

CREATE TABLE investments (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_type         text NOT NULL DEFAULT 'user' CHECK (owner_type IN ('user', 'household')),
    owner_user_id      uuid REFERENCES users (id) ON DELETE CASCADE,
    owner_household_id uuid REFERENCES households (id) ON DELETE CASCADE,
    type               text NOT NULL CHECK (type IN (
                           'SECURITY', 'MUTUAL_FUND', 'FIXED_INCOME', 'ETF', 'EQUITY', 'OTHER')),
    subtype            text,
    name               text NOT NULL CHECK (btrim(name) <> ''),
    code               text,
    isin               text,
    issuer             text,
    institution        text,
    quantity           numeric(20,8),
    amount             bigint NOT NULL DEFAULT 0,
    balance            bigint NOT NULL DEFAULT 0,
    currency           char(3) NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    status             text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'redeemed')),
    source             text NOT NULL DEFAULT 'synced' CHECK (source IN ('synced', 'manual')),
    external_id        text,
    connection_id      uuid REFERENCES connections (id) ON DELETE SET NULL,
    deleted_at         timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT investments_owner_exclusive CHECK (
        (owner_type = 'user' AND owner_user_id IS NOT NULL AND owner_household_id IS NULL)
        OR
        (owner_type = 'household' AND owner_household_id IS NOT NULL AND owner_user_id IS NULL)
    )
);

CREATE UNIQUE INDEX investments_source_external_id_key
    ON investments (source, external_id)
    WHERE external_id IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX investments_owner_user_idx
    ON investments (owner_user_id)
    WHERE deleted_at IS NULL;

CREATE INDEX investments_owner_household_idx
    ON investments (owner_household_id)
    WHERE deleted_at IS NULL;

CREATE INDEX investments_connection_id_idx
    ON investments (connection_id)
    WHERE connection_id IS NOT NULL AND deleted_at IS NULL;

-- +goose Down
DROP TABLE investments;

DROP INDEX accounts_connection_id_idx;
ALTER TABLE accounts DROP COLUMN connection_id;

DROP TABLE connections;
