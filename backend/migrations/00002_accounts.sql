-- +goose Up
-- Accounts and credit cards. Owner columns exist from day one; Part 02 only
-- writes personal (`owner_type='user'`) rows, Part 04 adds households.
--
-- Deviations from docs/assets/database.md, resolved at the Part 02 kickoff:
--   * `connection_id` is added by Part 05 (the `connections` table does not
--     exist yet).
--   * `owner_household_id` is a plain uuid here; its FK to `households` is
--     added by Part 04 for the same reason.
CREATE TABLE accounts (
    id                     uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name                   text NOT NULL CHECK (btrim(name) <> ''),
    type                   text NOT NULL CHECK (type IN (
                               'checking', 'savings', 'credit_card',
                               'cash', 'investment', 'other')),
    currency               char(3) NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    institution            text,
    account_number         text,
    credit_limit           bigint CHECK (credit_limit IS NULL OR credit_limit >= 0),
    credit_brand           text,
    credit_level           text,
    available_credit_limit bigint,
    balance_due_date       date,
    balance_close_date     date,
    minimum_payment        bigint,
    balance                bigint NOT NULL DEFAULT 0,
    owner_type             text NOT NULL DEFAULT 'user' CHECK (owner_type IN ('user', 'household')),
    owner_user_id          uuid REFERENCES users (id) ON DELETE CASCADE,
    owner_household_id     uuid,
    source                 text NOT NULL DEFAULT 'manual' CHECK (source IN ('manual', 'synced')),
    external_account_id    text,
    status                 text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'closed', 'archived')),
    deleted_at             timestamptz,
    created_at             timestamptz NOT NULL DEFAULT now(),
    updated_at             timestamptz NOT NULL DEFAULT now(),

    -- Exactly one owner column is set, and it matches owner_type.
    CONSTRAINT accounts_owner_exclusive CHECK (
        (owner_type = 'user' AND owner_user_id IS NOT NULL AND owner_household_id IS NULL)
        OR
        (owner_type = 'household' AND owner_household_id IS NOT NULL AND owner_user_id IS NULL)
    ),
    -- Pluggy creditData is only meaningful for credit cards.
    CONSTRAINT accounts_credit_fields_credit_card_only CHECK (
        type = 'credit_card'
        OR (credit_limit IS NULL
            AND credit_brand IS NULL
            AND credit_level IS NULL
            AND available_credit_limit IS NULL
            AND balance_due_date IS NULL
            AND balance_close_date IS NULL
            AND minimum_payment IS NULL)
    )
);

-- Provider sync natural key; soft-deleted rows must not block a re-sync.
CREATE UNIQUE INDEX accounts_source_external_account_id_key
    ON accounts (source, external_account_id)
    WHERE external_account_id IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX accounts_owner_user_idx
    ON accounts (owner_user_id)
    WHERE deleted_at IS NULL;

CREATE INDEX accounts_owner_household_idx
    ON accounts (owner_household_id)
    WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE accounts;
