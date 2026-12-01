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

- Rows are auto-provisioned by the API on the first authenticated request: `supabase_id` is the
  JWT `sub`, `email`/`display_name` are mirrored from the token. The table is created by the
  backend's embedded goose migrations at startup.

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

- v1 membership is **direct-add by email** (no invitation table/email flow). A household must
  always have at least one `owner`.
- Deleting a household is blocked while it still owns accounts (move or delete them first).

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
| credit_brand | text | Pluggy `creditData.brand` (read-only) |
| credit_level | text | Pluggy `creditData.level` (read-only) |
| available_credit_limit | bigint | Pluggy `creditData.availableCreditLimit` |
| balance_due_date | date | Pluggy `creditData.balanceDueDate` |
| balance_close_date | date | Pluggy `creditData.balanceCloseDate` |
| minimum_payment | bigint | Pluggy `creditData.minimumPayment` |
| statement_close_day | smallint | credit cards only (1–31); pre-filled from `balance_close_date`, user-editable |
| balance | bigint | optional; credit-card debt is **negative** |
| connection_id | uuid fk → connections.id null | added by part 05; sync traceability |
| owner_type | text | `user`/`household` |
| owner_user_id | uuid fk → users.id null | when owner_type = user |
| owner_household_id | uuid fk → households.id null | when owner_type = household |
| source | text | `manual`/`synced` |
| external_account_id | text null | provider account id (sync natural key) |
| status | text | `active`/`closed`/`archived` |
| deleted_at | timestamptz null | |
| created_at / updated_at | timestamptz | |

Constraints:
- Exactly one owner column set: `(owner_type='user' AND owner_user_id IS NOT NULL AND owner_household_id IS NULL) OR (owner_type='household' AND owner_household_id IS NOT NULL AND owner_user_id IS NULL)`.
- `status` CHECK: `active`/`closed`/`archived`.
- Credit fields only for `type='credit_card'` (CHECK; nullable otherwise).
- Partial unique index `(source, external_account_id)` where `external_account_id IS NOT NULL AND deleted_at IS NULL`.
- Deleting an account is a soft delete; its transactions are soft-deleted in the same transaction.

### categories

| column | type | notes |
|--------|------|-------|
| id | uuid pk | |
| name | text not null | |
| parent_id | uuid fk → categories.id null | |
| owner_type | text | `user`/`household` |
| owner_user_id / owner_household_id | uuid null | as accounts |
| external_category | text null | provider category label (enrichment mapping) |
| deleted_at | timestamptz null | |

- Exactly one owner column set (as `accounts`).
- Deleting a category is a soft delete; transactions referencing it have `category_id` set to null.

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
| source | text | `synced` in v1 (manual reserved for later) |
| external_id | text null | Pluggy investment id |
| connection_id | uuid fk → connections.id null | added by part 05; sync traceability |
| deleted_at | timestamptz null | |
| created_at / updated_at | timestamptz | |

Constraints: exactly one owner column set (as `accounts`). Partial unique index
`(source, external_id)` where `external_id IS NOT NULL AND deleted_at IS NULL`. Investments are
**read-only in v1** (no manual CRUD; rows come from Pluggy sync).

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
| status | text | `pending`/`posted`/`scheduled` |
| source | text | `manual`/`synced`/`system` |
| external_id | text null | Pluggy transaction id |
| posted_at | timestamptz null | actual posting time (scheduled/pending → posted) |
| created_by | uuid fk → users.id null | manual creator (audit) |
| installment_number | int null | Pluggy `creditCardMetadata.installmentNumber` |
| installment_total | int null | Pluggy `creditCardMetadata.totalInstallments` |
| installment_total_amount | bigint null | Pluggy `creditCardMetadata.totalAmount` (minor units) |
| installment_group_id | text null | purchase grouping key |
| external_bill_id | text null | provider `creditCardMetadata.billId` |
| note | text | |
| tags | text[] | |
| deleted_at | timestamptz null | |
| created_at / updated_at | timestamptz | |

Constraints:
- Partial unique index `(account_id, external_id)` where `source='synced' AND external_id IS NOT NULL AND deleted_at IS NULL`.
- Index `(account_id, date)`; partial index `(installment_group_id)` where not null.
- `status` CHECK: `pending`/`posted`/`scheduled`; `type` CHECK: `income`/`expense`/`transfer`.
- Installment CHECK: `installment_number > 0`, `installment_total > 0`,
  `installment_number <= installment_total`.
- Scheduled transactions are excluded from balances/spend/reconciliation by application rules.
- Transfer legs live in this table (`type='transfer'`) and are managed through `/transfers`; the API
  derives a read-only `transferId` from `transfers` (there is no column).

### transfers

| column | type | notes |
|--------|------|-------|
| id | uuid pk | |
| source_transaction_id | uuid fk → transactions.id | |
| target_transaction_id | uuid fk → transactions.id | |
| created_at | timestamptz | |

Constraints: `source_transaction_id <> target_transaction_id`; unique on each side (one transfer
leg per transaction). Both transactions use the same currency. Deleting a transfer soft-deletes
both legs and hard-deletes the link row; deleting an account cascades the same way for transfers
touching it.

### connections

| column | type | notes |
|--------|------|-------|
| id | uuid pk | |
| user_id | uuid fk → users.id not null | connecting user |
| provider | text not null default 'malvo' | adapter name (`malvo`, `mock`, …) |
| external_item_id | text unique not null | provider item id |
| institution_name | text | |
| owner_type | text not null default 'user' | `user`/`household` (destination space for synced resources) |
| owner_user_id | uuid fk → users.id null | when owner_type = user |
| owner_household_id | uuid fk → households.id null | when owner_type = household |
| status | text | `connected`/`syncing`/`error`/`disconnected` |
| last_synced_at | timestamptz null | |
| disconnected_at | timestamptz null | set by `DELETE /connections/:id` |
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

- `confidence` CHECK between 0 and 1.
- Unique index on `synced_transaction_id` where `status IN ('matched','ignored')`.
- Unique index on `manual_transaction_id` where `status='matched'` (a manual row matches once).
- `ignored` rows are keyed by `synced_transaction_id` so ignored items are never re-matched until
  the user un-ignores them. `manual_transaction_id` may be null for an unmatched synced row.

## Migrations

One `goose` migration per logical change, applied in order; forward-only in normal operation.
Seed default categories via a separate idempotent step.

Part 05 adds `connection_id` to `accounts` and `investments` via `ALTER TABLE` (the
`connections` table does not exist yet when parts 02–03 create those tables). For the same
reason, Part 02 creates `accounts.owner_household_id` as a plain uuid and Part 04 adds its FK when
it creates `households`. Part 02 ships the account soft delete; the transaction cascade is added
with the `transactions` table in Part 03.

## RLS

Not used — the backend is the sole DB client; authorization is in the application layer.

## Money notes

`bigint` minor units only (never `numeric`/`float` for money). Initially support 2-decimal
currencies only; the minor-unit exponent is implied by ISO 4217.

- Signed amounts: negative = outflow. Credit-card balances store debt as negative.
- Scheduled (`status='scheduled'`) rows never contribute to balances or spend totals.
- Pluggy decimals are converted at the sync boundary with `round(amount × 100)`.
