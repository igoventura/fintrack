# Domain Model

Reference for entities, ownership, and money rules. Load when working with accounts,
transactions, households, or reconciliation.

## Goals & Non-Goals

**Goals:** manage accounts + credit cards; manage transactions (manual); connect banks via
Pluggy (read-only sync of accounts, transactions and investments); reconcile synced vs. manual;
multi-user (personal + shared household); multi-currency (native currency per account, no
conversion in v1).

**Non-Goals (v1):** no payments/PIX; no FX conversion; no budgets/forecasts; no reports; no
mobile app.

## Entities

| Entity | Description |
|--------|-------------|
| **User** | A person identified by Supabase Auth (Google). Internal row auto-created on first API call. |
| **Household** | Optional group of users that can share accounts. Has members with roles. |
| **Membership** | Links a `User` to a `Household` with role `owner` / `admin` / `member`. |
| **Account** | A financial account or credit card. Has type, currency, institution, and an **owner** (user or household). |
| **Transaction** | A money movement in an account. Signed amount, date, description, category, type, status, source. |
| **Investment** | A position synced from Pluggy (fund, ETF, fixed income, equity, pension). Read-only in v1. |
| **Category** | User/household-defined grouping (e.g. "Groceries"). Optional parent for subcategories. |
| **Tag** | Free-form label on a transaction; stored as `text[]` on the transaction (not a separate table in v1). |
| **Connection** | A user's linked institution on Pluggy (a Pluggy *item*). Tracks sync status. |
| **ReconciliationMatch** | A link (or proposed link) between a synced and a manual transaction. |

## Account ownership ("both" mode)

Every account is exactly one of:

- **Personal** — owned by a `User`; visible only to that user.
- **Shared** — owned by a `Household`; visible to all members.

Categories and investments follow the same personal/shared ownership. The UI exposes a **context
switcher** (`Personal` vs each household) that scopes accounts, transactions, categories and
investments to the selected owner.

## Account types

`checking`, `savings`, `credit_card`, `cash`, `investment`, `other`.
Credit cards carry a `credit_limit` (minor units) plus read-only Pluggy `creditData` fields:
brand, level, available limit, balance due date, balance close date, and minimum payment. Manual
cards may set `credit_limit` only. Credit-card debt is stored as a **negative** balance (the user's
net position); sync negates Pluggy's positive outstanding balance.

## Transaction fields

`account_id`, `amount` (signed minor units), `currency`, `date`, `description`, `category_id`,
`type` (`income`/`expense`/`transfer`), `status` (`pending`/`posted`/`scheduled`), `source`
(`manual`/`synced`/`system`), `external_id` (provider id), `posted_at`, `created_by`, `note`, `tags`.
Credit-card installments also carry `installment_number`, `installment_total`,
`installment_total_amount`, `external_bill_id`, and an optional `installment_group_id`.

### Scheduled & future transactions

`status` is `pending` (awaiting settlement), `posted` (settled), or `scheduled` (known upcoming).
For scheduled rows, `date` is the scheduled date and `posted_at` is null. Scheduled transactions are
**excluded from balances, spend totals, and reconciliation** until they post. Recurrence rules are
out of scope in v1.

### Installments

Credit-card installments remain individual transactions. Pluggy `creditCardMetadata` is stored as
`installment_number`, `installment_total`, `installment_total_amount`, `external_bill_id`, and an
optional `installment_group_id` (Pluggy purchase id when available; otherwise a deterministic key).
The UI shows a `3/12` badge; grouping is a display concern in v1.

## Money & currency

- Amounts are **integer minor units** (cents) — never floats.
- Every amount carries its **currency** (ISO 4217). Normal transactions use the account currency.
- **No automatic FX conversion in v1**; reporting is per-currency.
- Pluggy transactions are stored in the account's native currency as returned by Pluggy.

## Transfers

A transfer is a `type = transfer` transaction plus a `transfers` row linking a source and target
transaction. Creation writes both sides atomically; deletion removes both sides. Both accounts must
have the same currency (no FX in v1). Transfers are exposed as an explicit `/api/v1/transfers`
resource and are excluded from reconciliation matching except for an exact external id.

## Feature requirements (summary)

- **FR-1 Auth** — Google sign-in via Supabase; backend verifies JWT and auto-provisions the user.
- **FR-2 Accounts** — CRUD; credit cards = `type=credit_card` + `credit_limit` plus read-only
  Pluggy credit fields; synced accounts carry `source=synced`.
- **FR-3 Transactions** — manual CRUD with filters (account/date/category/type/status) and
  pagination; installment metadata + `3/12` display; scheduled/future rows; transfers.
- **FR-4 Households** — CRUD, membership (direct-add by email in v1, roles, remove), shared accounts
  & categories, role-based authorization.
- **FR-5 Pluggy** — connect token flow, read-only account + transaction + investment sync,
  idempotent upserts, credit-card/installment/scheduled mapping, manual sync + webhooks, disconnect.
- **FR-6 Reconciliation** — match synced vs. manual (see `reconciliation.md`); transfers excluded
  except exact external id.
- **FR-7 Investments** — read-only listing of Pluggy investments (type/subtype, quantity,
  invested vs. current value). No manual buy/sell in v1.
