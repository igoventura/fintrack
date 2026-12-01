-- +goose Up
-- Categories, transactions and transfers. Ownership of a transaction is derived
-- from its account (transactions carry no owner columns), so every query scopes
-- through `accounts`.
--
-- Deviations from docs/assets/database.md, resolved at the Part 03 kickoff:
--   * `categories.owner_household_id` is a plain uuid until Part 04 adds the FK
--     (same reason as `accounts`).
--   * `transfers` links two transaction legs; deleting either leg cascades the
--     link row when a hard delete ever happens (app deletes are soft).
CREATE TABLE categories (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name              text NOT NULL CHECK (btrim(name) <> ''),
    parent_id         uuid REFERENCES categories (id) ON DELETE SET NULL,
    owner_type        text NOT NULL DEFAULT 'user' CHECK (owner_type IN ('user', 'household')),
    owner_user_id     uuid REFERENCES users (id) ON DELETE CASCADE,
    owner_household_id uuid,
    external_category text,
    deleted_at        timestamptz,

    CONSTRAINT categories_owner_exclusive CHECK (
        (owner_type = 'user' AND owner_user_id IS NOT NULL AND owner_household_id IS NULL)
        OR
        (owner_type = 'household' AND owner_household_id IS NOT NULL AND owner_user_id IS NULL)
    )
);

CREATE INDEX categories_owner_user_idx
    ON categories (owner_user_id)
    WHERE deleted_at IS NULL;

CREATE INDEX categories_owner_household_idx
    ON categories (owner_household_id)
    WHERE deleted_at IS NULL;

CREATE INDEX categories_parent_idx
    ON categories (parent_id)
    WHERE parent_id IS NOT NULL;

CREATE TABLE transactions (
    id                      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id              uuid NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    amount                  bigint NOT NULL,
    currency                char(3) NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    date                    date NOT NULL,
    description             text,
    category_id             uuid REFERENCES categories (id) ON DELETE SET NULL,
    type                    text NOT NULL CHECK (type IN ('income', 'expense', 'transfer')),
    status                  text NOT NULL DEFAULT 'posted'
                                CHECK (status IN ('pending', 'posted', 'scheduled')),
    source                  text NOT NULL DEFAULT 'manual'
                                CHECK (source IN ('manual', 'synced', 'system')),
    external_id             text,
    posted_at               timestamptz,
    created_by              uuid REFERENCES users (id) ON DELETE SET NULL,
    installment_number      int CHECK (installment_number IS NULL OR installment_number > 0),
    installment_total       int CHECK (installment_total IS NULL OR installment_total > 0),
    installment_total_amount bigint,
    installment_group_id    text,
    external_bill_id        text,
    note                    text,
    tags                    text[] NOT NULL DEFAULT '{}',
    deleted_at              timestamptz,
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT transactions_installment_number_valid CHECK (
        installment_number IS NULL
        OR installment_total IS NULL
        OR installment_number <= installment_total
    )
);

-- Provider sync natural key; soft-deleted rows must not block a re-sync.
CREATE UNIQUE INDEX transactions_account_external_id_key
    ON transactions (account_id, external_id)
    WHERE source = 'synced' AND external_id IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX transactions_account_date_idx
    ON transactions (account_id, date);

CREATE INDEX transactions_category_idx
    ON transactions (category_id)
    WHERE category_id IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX transactions_installment_group_idx
    ON transactions (installment_group_id)
    WHERE installment_group_id IS NOT NULL;

CREATE TABLE transfers (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    source_transaction_id uuid NOT NULL UNIQUE REFERENCES transactions (id) ON DELETE CASCADE,
    target_transaction_id uuid NOT NULL UNIQUE REFERENCES transactions (id) ON DELETE CASCADE,
    created_at            timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT transfers_distinct_legs CHECK (source_transaction_id <> target_transaction_id)
);

-- +goose Down
DROP TABLE transfers;
DROP TABLE transactions;
DROP TABLE categories;
