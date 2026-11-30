# Database Schema

Reference for tables, constraints, money handling, and migrations. Load for any backend work
touching persistence.

## Conventions

- PostgreSQL (Supabase). Migrations: `goose` SQL in `backend/migrations/`.
- IDs: `uuid` default `gen_random_uuid()`.
- Timestamps: `created_at timestamptz default now()`, `updated_at timestamptz` (app/trigger).
- Soft delete: `deleted_at timestamptz null`; lists filter `deleted_at is null`.
- Money: `bigint` minor units, always paired with `currency char(3)`. Signed (negative = outflow).
- Enums: `text` + `CHECK` constraints (not `CREATE TYPE`).
- Naming: snake_case, plural tables.

## Tables

### users — Supabase identity mirror

| column | type | notes |
|--------|------|-------|
| id | uuid pk | internal id |
| supabase_id | text unique not null | `sub` from JWT |
| email | text unique not null | |
| display_name | text | |
| created_at / updated_at | timestamptz | |

### households

| column | type | notes |
|--------|------|-------|
| id | uuid pk | |
| name | text not null | |
| created_by | uuid fk → users.id | |
| created_at / updated_at | timestamptz | |

### household_members

| column | type | notes |
|--------|------|-------|
| household_id | uuid fk → households.id | pk |
| user_id | uuid fk → users.id | pk |
| role | text | `owner`/`admin`/`member` |
| created_at | timestamptz | |

### accounts

| column | type | notes |
|--------|------|-------|
| id | uuid pk | |
| name | text not null | |
| type | text | `checking`/`savings`/`credit_card`/`cash`/`investment`/`other` |
| currency | char(3) not null | ISO 4217 |
| institution | text | |
| account_number | text | masked |
| credit_limit | bigint | credit cards only |
| balance | bigint | optional |
| owner_type | text | `user`/`household` |
| owner_user_id | uuid fk → users.id null | when owner_type = user |
| owner_household_id | uuid fk → households.id null | when owner_type = household |
| source | text | `manual`/`pluggy` |
| pluggy_account_id | text null | sync natural key |
| status | text | `active`/`closed`/`archived` |
| deleted_at | timestamptz null | |
| created_at / updated_at | timestamptz | |

Constraints:
- Exactly one owner column set: `(owner_type='user' AND owner_user_id IS NOT NULL AND owner_household_id IS NULL) OR (owner_type='household' AND owner_household_id IS NOT NULL AND owner_user_id IS NULL)`.
- Partial unique index `(source, pluggy_account_id)` where not null.

### categories

| column | type | notes |
|--------|------|-------|
| id | uuid pk | |
| name | text not null | |
| parent_id | uuid fk → categories.id null | |
| owner_type | text | `user`/`household` |
| owner_user_id / owner_household_id | uuid null | as accounts |
| pluggy_category | text null | enrichment mapping |
| deleted_at | timestamptz null | |

### investments

| column | type | notes |
|--------|------|-------|
| id | uuid pk | |
| owner_type | text | `user`/`household` |
| owner_user_id | uuid fk → users.id null | when owner_type = user |
| owner_household_id | uuid fk → households.id null | when owner_type = household |
| type | text | `SECURITY`/`MUTUAL_FUND`/`FIXED_INCOME`/`ETF`/`EQUITY`/`OTHER` |
| subtype | text | `PGBL`/`RETIREMENT`/`INVESTMENT_FUND`/`CDB`/`ETF`/`REAL_ESTATE_FUND`/… |
| name | text | |
| code | text | ticker (e.g. `ISUS11`) |
| isin | text | |
| issuer | text | |
| institution | text | |
| quantity | numeric(20,8) | shares/units (not money) |
| amount | bigint | total invested (minor units) |
| balance | bigint | current value (minor units) |
| currency | char(3) | |
| status | text | `active`/`redeemed` |
| source | text | `pluggy`/`manual` |
| external_id | text null | Pluggy investment id |
| deleted_at | timestamptz null | |
| created_at / updated_at | timestamptz | |

Constraints: exactly one owner column set (as `accounts`). Partial unique index
`(source, external_id)` where not null. Investments are **read-only in v1** (no manual CRUD;
rows come from Pluggy sync).

### transactions

| column | type | notes |
|--------|------|-------|
| id | uuid pk | |
| account_id | uuid fk → accounts.id not null | |
| amount | bigint not null | signed minor units |
| currency | char(3) not null | account currency |
| date | date not null | posting date |
| description | text | |
| category_id | uuid fk → categories.id null | |
| type | text | `income`/`expense`/`transfer` |
| status | text | `pending`/`posted` |
| source | text | `manual`/`pluggy`/`system` |
| external_id | text null | Pluggy transaction id |
| note | text | |
| tags | text[] | |
| deleted_at | timestamptz null | |
| created_at / updated_at | timestamptz | |

Constraints:
- Partial unique index `(account_id, external_id)` where `source='pluggy' AND external_id IS NOT NULL`.
- Index `(account_id, date)`.

### transfers

| column | type | notes |
|--------|------|-------|
| id | uuid pk | |
| source_transaction_id | uuid fk → transactions.id | |
| target_transaction_id | uuid fk → transactions.id | |
| created_at | timestamptz | |

### pluggy_connections

| column | type | notes |
|--------|------|-------|
| id | uuid pk | |
| user_id | uuid fk → users.id not null | |
| pluggy_item_id | text unique not null | |
| institution_name | text | |
| status | text | `connected`/`syncing`/`error`/`disconnected` |
| last_synced_at | timestamptz null | |
| created_at / updated_at | timestamptz | |

### reconciliation_matches

| column | type | notes |
|--------|------|-------|
| id | uuid pk | |
| manual_transaction_id | uuid fk → transactions.id null | |
| synced_transaction_id | uuid fk → transactions.id not null | |
| confidence | numeric(3,2) | 0.00–1.00 |
| method | text | `external_id`/`amount_date`/`description`/`manual` |
| status | text | `matched`/`suggested`/`ignored` |
| created_at / updated_at | timestamptz | |

- Unique index on `synced_transaction_id` where `status='matched'`.
- `ignored` rows keyed by `synced_transaction_id` so ignored items are never re-matched.

## Migrations

One `goose` migration per logical change, applied in order; forward-only in normal operation.
Seed default categories via a separate idempotent step.

## RLS

Not used — the backend is the sole DB client; authorization is in the application layer.

## Money notes

`bigint` minor units only (never `numeric`/`float` for money). Initially support 2-decimal
currencies only; the minor-unit exponent is implied by ISO 4217.
