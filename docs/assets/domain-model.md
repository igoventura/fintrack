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
| **Tag** | Free-form label on a transaction. |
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
Credit cards carry a `credit_limit` (minor units).

## Transaction fields

`account_id`, `amount` (signed minor units), `currency`, `date`, `description`, `category_id`,
`type` (`income`/`expense`/`transfer`), `status` (`pending`/`posted`), `source`
(`manual`/`pluggy`/`system`), `external_id` (Pluggy id), `note`, `tags`.

## Money & currency

- Amounts are **integer minor units** (cents) — never floats.
- Every amount carries its **currency** (ISO 4217). Normal transactions use the account currency.
- **No automatic FX conversion in v1**; reporting is per-currency.
- Pluggy transactions are stored in the account's native currency as returned by Pluggy.

## Transfers

A transfer is a `type = transfer` transaction plus a `transfers` row linking a source and target
transaction. Creation writes both sides atomically; deletion removes both sides.

## Feature requirements (summary)

- **FR-1 Auth** — Google sign-in via Supabase; backend verifies JWT and auto-provisions the user.
- **FR-2 Accounts** — CRUD; credit cards = `type=credit_card` + `credit_limit`; pluggy accounts
  marked `source=pluggy`.
- **FR-3 Transactions** — manual CRUD with filters (account/date/category/type/status) and
  pagination; transfers.
- **FR-4 Households** — CRUD, membership (invite/roles/remove), shared accounts & categories,
  role-based authorization.
- **FR-5 Pluggy** — connect token flow, read-only account + transaction + investment sync,
  idempotent upserts, manual sync + webhooks.
- **FR-6 Reconciliation** — match synced vs. manual (see `reconciliation.md`).
- **FR-7 Investments** — read-only listing of Pluggy investments (type/subtype, quantity,
  invested vs. current value). No manual buy/sell in v1.
